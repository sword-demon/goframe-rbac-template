//go:build integration

package integration_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/generated"
)

// codegenFixtureController registers itself from init, exactly as a generated
// module will, so the server started by TestMain must bind it without any edit
// to cmd.go.
type codegenFixtureReq struct {
	g.Meta `path:"/codegen-fixture/ping" method:"get"`
}

type codegenFixtureRes struct {
	Pong string `json:"pong"`
}

type codegenFixtureController struct{}

func (c *codegenFixtureController) Ping(_ context.Context, _ *codegenFixtureReq) (*codegenFixtureRes, error) {
	return &codegenFixtureRes{Pong: "pong"}, nil
}

func init() {
	generated.Register(&codegenFixtureController{})
}

func TestGeneratedControllerIsBoundAtInit(t *testing.T) {
	session := adminSession(t)

	res := session.do(t, http.MethodGet, "/api/v1/codegen-fixture/ping", nil)
	expect(t, res, http.StatusOK, "OK")

	data := decodeData[codegenFixtureRes](t, res)
	if data.Pong != "pong" {
		t.Fatalf("pong = %q, want %q; body=%s", data.Pong, "pong", res.raw)
	}
}
