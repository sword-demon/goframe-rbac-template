package cmd

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gproc"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/health"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/config"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/job"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/schedule"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/task"
	"github.com/sword-demon/goframe-rbac-template/utility/db"
)

const (
	// defaultAddress is where the probes listen when nothing configures it.
	defaultAddress = ":8100"
	// addressEnv overrides the configured address in containers.
	addressEnv = "JOB_HTTP_ADDRESS"
	// shutdownGrace is how long a shutdown waits for running tasks to finish.
	shutdownGrace = 10 * time.Second
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start the job scheduler",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			if err = db.ConfigureDatabase(); err != nil {
				return err
			}
			return run(ctx)
		},
	}
)

// run wires the process: align the registry with the database, start one cron
// entry per schedulable job, start the claim loop, and keep the probes up until a
// shutdown signal arrives.
func run(ctx context.Context) error {
	runCtx, stop := context.WithCancel(ctx)
	defer stop()

	service := job.New(config.New())
	service.RegisterBuiltins()
	schedules, err := service.Sync(runCtx)
	if err != nil {
		return err
	}
	g.Log().Infof(runCtx,
		"job: %d task(s) registered in code, %d scheduled",
		len(task.Definitions()), len(schedules),
	)

	state := health.NewState()
	runner := job.NewRunner(service, state.Touch)
	scheduler := schedule.New(service)
	if scheduled := scheduler.Start(runCtx, schedulerJobs(schedules)); scheduled != len(schedules) {
		g.Log().Warningf(runCtx, "job: %d of %d job(s) could not be scheduled", len(schedules)-scheduled, len(schedules))
	}

	server := newServer(runCtx, state)
	server.Start()
	defer func() {
		if err := server.Shutdown(); err != nil {
			g.Log().Warningf(runCtx, "job: http shutdown failed: %v", err)
		}
	}()

	gproc.AddSigHandlerShutdown(func(sig os.Signal) {
		g.Log().Infof(runCtx, "job: received %s, stopping the scheduler", sig)
		stop()
		scheduler.Stop()
	})
	go runner.Loop(runCtx)

	g.Listen()
	if !runner.Wait(shutdownGrace) {
		g.Log().Warningf(runCtx, "job: gave up waiting for running tasks after %s", shutdownGrace)
	}
	g.Log().Info(runCtx, "job: stopped")
	return nil
}

// newServer builds the probe server. It listens on its own port, separate from the
// admin API, because the scheduler is deployed as its own service.
func newServer(ctx context.Context, state *health.State) *ghttp.Server {
	server := ghttp.GetServer("job")
	server.SetAddr(address(ctx))
	server.SetDumpRouterMap(false)
	handler := health.NewHandler(state)
	server.BindHandler("/healthz", handler.Liveness)
	server.BindHandler("/readyz", handler.Readiness)
	return server
}

// address resolves the probe address: the environment wins over the configuration
// file, which wins over the default port.
func address(ctx context.Context) string {
	if fromEnv := strings.TrimSpace(os.Getenv(addressEnv)); fromEnv != "" {
		return fromEnv
	}
	return g.Cfg().MustGet(ctx, "scheduler.address", defaultAddress).String()
}

// schedulerJobs adapts the alignment result to what the cron scheduler needs.
func schedulerJobs(schedules []job.Schedule) []schedule.Job {
	jobs := make([]schedule.Job, 0, len(schedules))
	for _, item := range schedules {
		jobs = append(jobs, schedule.Job{ID: item.JobID, Code: item.Code, CronExpr: item.CronExpr})
	}
	return jobs
}
