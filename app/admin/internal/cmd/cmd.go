package cmd

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/boot"
	auditController "github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/audit"
	authController "github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/auth"
	deptController "github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/dept"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/health"
	menuController "github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/menu"
	permissionController "github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/permission"
	profileController "github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/profile"
	roleController "github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/role"
	userController "github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/user"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/auth"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/requestfmt"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			if err = boot.ConfigureDatabase(); err != nil {
				return err
			}
			if err = container.Init(ctx); err != nil {
				return err
			}
			go startBackgroundTasks(ctx)

			s := NewServer()
			s.Run()
			return nil
		},
	}
)

// NewServer builds the HTTP server with middleware and routes. It does not
// start listening, so tests can bind it to a random port.
func NewServer() *ghttp.Server {
	g.Log().SetCtxKeys("request_id")
	s := g.Server()
	if strings.EqualFold(os.Getenv("ENABLE_SWAGGER"), "false") {
		s.SetSwaggerPath("")
		s.SetOpenApiPath("")
	}
	s.Use(response.Middleware, requestfmt.Middleware)
	s.BindHandler("/healthz", health.Liveness)
	s.BindHandler("/readyz", health.Readiness)
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(auth.Middleware(container.Token))
		group.Bind(
			authController.NewV1(),
			auditController.NewV1(),
			deptController.NewV1(),
			menuController.NewV1(),
			permissionController.NewV1(),
			profileController.NewV1(),
			roleController.NewV1(),
			userController.NewV1(),
		)
	})
	return s
}

func startBackgroundTasks(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := container.Token.Cleanup(ctx); err != nil {
				g.Log().Warning(ctx, "token cleanup failed:", err)
			}
			if err := container.Audit.Cleanup(ctx, 180); err != nil {
				g.Log().Warning(ctx, "audit cleanup failed:", err)
			}
		}
	}
}
