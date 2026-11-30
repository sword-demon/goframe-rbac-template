package main

import (
	"context"
	"fmt"
	"os"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/boot"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
)

func main() {
	ctx := gctx.GetInitCtx()
	password := os.Getenv("ADMIN_INITIAL_PASSWORD")
	if password == "" {
		fmt.Fprintln(os.Stderr, "ADMIN_INITIAL_PASSWORD is required")
		os.Exit(1)
	}
	if err := run(ctx, password); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	g.Log().Info(ctx, "seed completed")
}

func run(ctx context.Context, password string) error {
	if err := boot.ConfigureDatabase(); err != nil {
		return err
	}
	if err := container.Init(ctx); err != nil {
		return err
	}
	return boot.Seed(ctx, password)
}
