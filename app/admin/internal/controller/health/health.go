package health

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func Liveness(r *ghttp.Request) {
	r.Response.WriteJson(g.Map{"status": "ok"})
}

func Readiness(r *ghttp.Request) {
	if err := g.DB().PingMaster(); err != nil {
		r.Response.Status = 503
		r.Response.WriteJson(g.Map{"status": "unavailable"})
		return
	}
	r.Response.WriteJson(g.Map{"status": "ready"})
}
