package response

import (
	"context"
	"errors"
	"mime"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

type Response struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

var streamContentTypes = []string{"text/event-stream", "application/octet-stream", "multipart/x-mixed-replace"}

// SetCreated marks a successful create response with HTTP 201.
func SetCreated(ctx context.Context) {
	if request := g.RequestFromCtx(ctx); request != nil {
		request.Response.Status = http.StatusCreated
	}
}

// WriteFile writes a downloadable file to the response. The response envelope
// is skipped for it, so the bytes reach the client unchanged.
func WriteFile(ctx context.Context, filename string, content []byte) error {
	request := g.RequestFromCtx(ctx)
	if request == nil {
		return gerror.NewCode(consts.CodeInternalError, "请求上下文缺失")
	}
	request.Response.Header().Set("Content-Type", "application/octet-stream")
	request.Response.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	request.Response.Write(content)
	return nil
}

// Middleware writes the unified response envelope and maps errors to HTTP status.
func Middleware(r *ghttp.Request) {
	requestID := guid.S()
	r.Response.Header().Set("X-Request-Id", requestID)
	r.SetCtx(reqctx.WithRequestID(r.Context(), requestID))
	r.SetCtxVar("request_id", requestID)

	r.Middleware.Next()

	if r.Response.BufferLength() > 0 || r.Response.BytesWritten() > 0 {
		return
	}
	mediaType, _, _ := mime.ParseMediaType(r.Response.Header().Get("Content-Type"))
	for _, contentType := range streamContentTypes {
		if mediaType == contentType {
			return
		}
	}

	var (
		err        = r.GetError()
		data       = r.GetHandlerResponse()
		statusCode = r.Response.Status
		code       = consts.CodeOK
		message    = "OK"
	)
	if err != nil {
		code, message = mapError(r, err)
		if carrier, ok := errorDataOf(err); ok {
			data = carrier.Data()
		}
	} else if statusCode == http.StatusNotFound {
		code, message = consts.CodeNotFound, consts.CodeNotFound.Message()
	} else if statusCode == http.StatusForbidden {
		code, message = consts.CodeForbidden, consts.CodeForbidden.Message()
	} else if statusCode >= http.StatusBadRequest {
		code, message = consts.CodeBadRequest, http.StatusText(statusCode)
	}
	if err != nil {
		statusCode = code.HTTPStatus()
	} else if statusCode == 0 {
		statusCode = code.HTTPStatus()
	}
	r.Response.Status = statusCode
	r.Response.WriteJson(Response{
		Code:    code.Key(),
		Message: message,
		Data:    data,
	})
}

// errorData is an error that carries a body next to its code, such as the
// row errors of a failed import.
type errorData interface {
	Data() any
}

// errorData extracts the body of an error that carries one.
func errorDataOf(err error) (errorData, bool) {
	var carrier errorData
	if errors.As(err, &carrier) {
		return carrier, true
	}
	return nil, false
}

func mapError(r *ghttp.Request, err error) (consts.BizCode, string) {
	code, message := mapErrorCode(err)
	if code == consts.CodeInternalError || code == consts.CodeDatabaseError {
		g.Log().Error(r.Context(), err)
	}
	return code, message
}

func mapErrorCode(err error) (consts.BizCode, string) {
	code := gerror.Code(err)
	if bizCode, ok := code.(consts.BizCode); ok {
		if bizCode == consts.CodeInternalError || bizCode == consts.CodeDatabaseError {
			return bizCode, bizCode.Message()
		}
		return bizCode, err.Error()
	}
	switch code.Code() {
	case gcode.CodeInvalidParameter.Code():
		return consts.CodeBadRequest, consts.CodeBadRequest.Message()
	case gcode.CodeValidationFailed.Code():
		return consts.CodeValidationFailed, err.Error()
	case gcode.CodeNotFound.Code():
		return consts.CodeNotFound, consts.CodeNotFound.Message()
	case gcode.CodeNotAuthorized.Code():
		return consts.CodeTokenInvalid, consts.CodeTokenInvalid.Message()
	case gcode.CodeInternalError.Code(), gcode.CodeUnknown.Code():
		return consts.CodeInternalError, consts.CodeInternalError.Message()
	default:
		return consts.CodeInternalError, consts.CodeInternalError.Message()
	}
}
