package main

import (
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/os/gctx"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/cmd"
)

func main() {
	// sys_job stores 5-field cron expressions that are evaluated in UTC (spec
	// decision 7), and gcron reads the process clock. Running the process on UTC
	// makes the schedule fire on UTC boundaries and every timestamp written to
	// sys_job/sys_job_run unambiguous, without a conversion at every call site.
	time.Local = time.UTC
	cmd.Main.Run(gctx.GetInitCtx())
}
