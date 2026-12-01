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
	// reconcileInterval is how often the process re-reads sys_job. It matches the
	// claim loop's cadence: an edit saved in the admin has to reach the executor
	// within a couple of seconds, and one round is a single indexed query against a
	// table holding one row per registered task.
	reconcileInterval = 2 * time.Second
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

// run wires the process: align the registry with the database, register one cron
// entry per schedulable job, start the claim loop and the reconcile round, and keep
// the probes up until a shutdown signal arrives.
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
	if result := scheduler.Reconcile(runCtx, schedulerJobs(schedules)); result.Skipped > 0 {
		g.Log().Warningf(runCtx, "job: %d of %d job(s) could not be scheduled", result.Skipped, len(schedules))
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
	go reconcileLoop(runCtx, service, scheduler)

	g.Listen()
	if !runner.Wait(shutdownGrace) {
		g.Log().Warningf(runCtx, "job: gave up waiting for running tasks after %s", shutdownGrace)
	}
	g.Log().Info(runCtx, "job: stopped")
	return nil
}

// reconcileLoop keeps the cron entries in line with sys_job, so an edit saved in the
// admin takes effect without a restart: the row is the configuration, and one round
// is enough to make the executor honour it.
//
// It runs on its own goroutine and cancels with the process, so a slow (or blocked)
// read delays the next reconcile and never the claim loop.
func reconcileLoop(ctx context.Context, service *job.Service, scheduler *schedule.Scheduler) {
	ticker := time.NewTicker(reconcileInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			schedules, err := service.Schedulable(ctx)
			if err != nil {
				// The entries stay as they are: a database that is briefly away must
				// not unschedule everything.
				if ctx.Err() == nil {
					g.Log().Warningf(ctx, "job: cannot reload sys_job, the schedule is unchanged: %v", err)
				}
				continue
			}
			if result := scheduler.Reconcile(ctx, schedulerJobs(schedules)); result.Changed() {
				g.Log().Infof(ctx,
					"job: schedule reconciled: %d added, %d updated, %d removed, %d live",
					result.Added, result.Updated, result.Removed, result.Live,
				)
			}
		}
	}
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
