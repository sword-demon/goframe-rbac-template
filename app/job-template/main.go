package main

import (
	"github.com/gogf/gf/v2/os/gctx"

	"github.com/sword-demon/goframe-rbac-template/app/job-template/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
