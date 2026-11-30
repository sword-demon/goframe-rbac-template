package requestfmt

import (
	"bytes"
	"encoding/json"
	"mime"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

// Middleware rejects syntactically invalid JSON bodies before handler binding.
// GoFrame treats malformed JSON as an empty map, which would otherwise surface
// as a field validation error rather than the contractually required 400.
func Middleware(r *ghttp.Request) {
	if err := validateJSON(r); err != nil {
		r.SetError(gerror.NewCode(consts.CodeBadRequest, err.Error()))
		return
	}
	r.Middleware.Next()
}

func validateJSON(r *ghttp.Request) error {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	body := bytes.TrimSpace(r.GetBody())
	if len(body) == 0 {
		return nil
	}
	jsonType := mediaType == "application/json" || strings.HasSuffix(mediaType, "+json")
	if !jsonType && body[0] != '{' && body[0] != '[' {
		return nil
	}
	if json.Valid(body) {
		return nil
	}
	return gerror.New("请求体不是合法 JSON")
}
