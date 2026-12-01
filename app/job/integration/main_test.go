//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/config"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/job"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/task"
	dbconfig "github.com/sword-demon/goframe-rbac-template/utility/db"
)

// Test task codes. They are registered in TestMain before the service boots, the
// same way the production binary fills its registry, so the tests execute through
// the real lookup path instead of a stubbed one.
const (
	fastTask    = "test.fast"
	slowTask    = "test.slow"
	panicTask   = "test.panic"
	timeoutTask = "test.timeout"
)

const (
	// slowTaskDuration is how long the slow task runs: long enough that a second
	// trigger provably arrives while it is still executing, short enough that the
	// suite still runs twice (MySQL and PostgreSQL) in a reasonable time.
	slowTaskDuration = 5 * time.Second
	// panicSentinel is what the panicking task panics with.
	panicSentinel = "it-panic-sentinel"
	// panicArgument stands in for a task's input or credential: it reaches the
	// failing frame, and must never be written to the execution record.
	panicArgument = "it-task-argument-secret"
)

// testDB is the disposable database or schema this run owns.
var testDB *testDatabase

// service is the scheduler service every runner in this suite shares. It is built
// once because RegisterBuiltins must not run twice in one process.
var service *job.Service

// executions records what the test handlers really did, which is the evidence the
// database cannot give on its own: how often a handler body ran, and how many of
// them ran at the same time.
var executions = newRecorder()

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) (code int) {
	ctx := context.Background()
	mysql.SetLogger(log.New(io.Discard, "", 0))

	rawDSN := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if rawDSN == "" {
		return fail("TEST_DATABASE_DSN is not set; run `make test-integration` for MySQL or `make test-integration-pg` for PostgreSQL from app/job")
	}

	db, err := newTestDatabase(rawDSN)
	if err != nil {
		return fail("%v", err)
	}
	testDB = db
	defer db.close()
	if err = db.waitForReady(90 * time.Second); err != nil {
		return fail("%v", err)
	}
	if err = db.createIsolation(ctx); err != nil {
		return fail("%v", err)
	}
	fmt.Fprintf(os.Stderr, "[integration] %s isolation %s\n", db.dialect, db.schema)

	databaseConfigured := false
	defer func() {
		// The application pool must be gone before the isolation is dropped.
		if databaseConfigured {
			_ = g.DB().Close(ctx)
		}
		if err := db.dropIsolation(ctx); err != nil {
			fail("%v", err)
			if code == 0 {
				code = 1
			}
		}
	}()

	if err = db.applyMigrations(ctx); err != nil {
		return fail("migrations: %v", err)
	}

	os.Setenv("DATABASE_DSN", db.appLink())
	if err = dbconfig.ConfigureDatabase(); err != nil {
		return fail("configure database: %v", err)
	}
	databaseConfigured = true

	// The registry is filled before the service aligns it with the database: the
	// test tasks are ordinary definitions, so they get ordinary sys_job rows.
	registerTestTasks()
	service = job.New(config.New())
	service.RegisterBuiltins()
	schedules, err := service.Sync(ctx)
	if err != nil {
		return fail("sync the registry with sys_job: %v", err)
	}
	if rows, countErr := g.DB().Model("sys_job").Count(); countErr != nil {
		return fail("count sys_job: %v", countErr)
	} else if rows != len(task.Definitions()) {
		return fail("sys_job rows = %d, want %d (one per registered task)", rows, len(task.Definitions()))
	}
	fmt.Fprintf(os.Stderr,
		"[integration] %d task(s) registered, %d scheduled\n", len(task.Definitions()), len(schedules))

	return m.Run()
}

// fail reports an integration setup error and returns the exit code that marks the
// run as failed.
func fail(format string, args ...any) int {
	fmt.Fprintln(os.Stderr, "[integration] "+fmt.Sprintf(format, args...))
	return 1
}

// registerTestTasks adds the four handlers the scenarios need. They cover the
// shapes a real task fails in: a quick success, an execution long enough to
// overlap, a panic, and a handler that outlives its timeout.
func registerTestTasks() {
	task.MustRegister(task.Definition{
		Code:           fastTask,
		Name:           "集成测试-快速任务",
		DefaultCron:    "* * * * *",
		DefaultTimeout: 60,
		DefaultOverlap: "skip",
		PermissionCode: "job:run",
		Handler:        fastHandler,
	})
	task.MustRegister(task.Definition{
		Code:           slowTask,
		Name:           "集成测试-慢任务",
		DefaultCron:    "* * * * *",
		DefaultTimeout: 60,
		DefaultOverlap: "skip",
		PermissionCode: "job:run",
		Handler:        slowHandler,
	})
	task.MustRegister(task.Definition{
		Code:           panicTask,
		Name:           "集成测试-panic 任务",
		DefaultCron:    "* * * * *",
		DefaultTimeout: 60,
		DefaultOverlap: "skip",
		PermissionCode: "job:run",
		Handler:        panicHandler,
	})
	task.MustRegister(task.Definition{
		Code:           timeoutTask,
		Name:           "集成测试-超时任务",
		DefaultCron:    "* * * * *",
		DefaultTimeout: consts.MinTimeoutSeconds,
		DefaultOverlap: "skip",
		PermissionCode: "job:run",
		Handler:        timeoutHandler,
	})
}

// fastHandler succeeds quickly, with just enough delay for two claim rounds to
// interleave.
func fastHandler(context.Context) (string, error) {
	executions.enter(fastTask)
	defer executions.leave(fastTask)
	time.Sleep(20 * time.Millisecond)
	return "fast", nil
}

// slowHandler runs for slowTaskDuration and honours ctx, so it can be used both for
// overlap scenarios and for a shutdown without leaking a goroutine.
func slowHandler(ctx context.Context) (string, error) {
	executions.enter(slowTask)
	defer executions.leave(slowTask)
	timer := time.NewTimer(slowTaskDuration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-timer.C:
		return "slow", nil
	}
}

// panicHandler fails the way a real handler fails: inside its own code, with a
// value it owns. The argument is the sort of thing a task holds and that must never
// be written to the execution record.
func panicHandler(ctx context.Context) (string, error) {
	executions.enter(panicTask)
	defer executions.leave(panicTask)
	failOnArgument(ctx, panicArgument)
	return "", nil
}

// failOnArgument is where the panic happens. argument is used — it is logged, the
// way a task would log its input — but the panic value carries only the sentinel.
//
//go:noinline
func failOnArgument(ctx context.Context, argument string) {
	g.Log().Debugf(ctx, "job integration: %s failed while handling %q", panicTask, argument)
	panic(panicSentinel)
}

// timeoutHandler blocks until its context is done, which is what a task that
// outlives timeout_seconds looks like.
func timeoutHandler(ctx context.Context) (string, error) {
	executions.enter(timeoutTask)
	defer executions.leave(timeoutTask)
	<-ctx.Done()
	return "", ctx.Err()
}

// recorder counts handler invocations and how many of them overlapped.
type recorder struct {
	mu          sync.Mutex
	invocations map[string]int
	inFlight    map[string]int
	peak        map[string]int
}

func newRecorder() *recorder {
	return &recorder{
		invocations: make(map[string]int),
		inFlight:    make(map[string]int),
		peak:        make(map[string]int),
	}
}

// enter records the start of one invocation.
func (r *recorder) enter(code string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.invocations[code]++
	r.inFlight[code]++
	if r.inFlight[code] > r.peak[code] {
		r.peak[code] = r.inFlight[code]
	}
}

// leave records the end of one invocation.
func (r *recorder) leave(code string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.inFlight[code]--
}

// count returns how many times the handler ran.
func (r *recorder) count(code string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.invocations[code]
}

// maxInFlight returns the highest number of concurrent invocations seen.
func (r *recorder) maxInFlight(code string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.peak[code]
}

// reset forgets everything, so each scenario starts from its own numbers.
func (r *recorder) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.invocations = make(map[string]int)
	r.inFlight = make(map[string]int)
	r.peak = make(map[string]int)
}
