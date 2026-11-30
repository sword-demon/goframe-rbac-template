package response

import (
	"errors"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

func TestMapErrorCode(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want consts.BizCode
	}{
		{"unauthorized", gerror.NewCode(gcode.CodeNotAuthorized), consts.CodeTokenInvalid},
		{"invalid parameter", gerror.NewCode(gcode.CodeInvalidParameter), consts.CodeBadRequest},
		{"validation", gerror.NewCode(gcode.CodeValidationFailed), consts.CodeValidationFailed},
		{"not found", gerror.NewCode(gcode.CodeNotFound), consts.CodeNotFound},
		{"internal", gerror.NewCode(gcode.CodeInternalError), consts.CodeInternalError},
		{"raw", errors.New("boom"), consts.CodeInternalError},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, _ := mapErrorCode(test.err)
			if got != test.want {
				t.Fatalf("got %q (%d), want %q (%d)", got.Key(), got.Code(), test.want.Key(), test.want.Code())
			}
		})
	}
}
