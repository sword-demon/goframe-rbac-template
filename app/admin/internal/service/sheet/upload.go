package sheet

import (
	"context"
	"fmt"
	"io"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

// UploadField is the multipart form field the import request carries.
const UploadField = "file"

// ReadUpload reads the uploaded spreadsheet of an import request. The file is
// read once and capped, so an oversized upload never reaches the parser.
func ReadUpload(ctx context.Context) ([]byte, error) {
	request := g.RequestFromCtx(ctx)
	if request == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "导入文件缺失")
	}
	return ReadUploadFile(request.GetUploadFile(UploadField))
}

// ReadUploadFile reads an uploaded spreadsheet, capped at the import limit.
func ReadUploadFile(file *ghttp.UploadFile) ([]byte, error) {
	if file == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "导入文件缺失")
	}
	if file.Size > MaxImportBytes {
		return nil, limitError(fmt.Sprintf("导入文件不能超过 %d MB", MaxImportBytes>>20))
	}
	reader, err := file.Open()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "导入文件无法读取")
	}
	defer func() {
		_ = reader.Close()
	}()
	content, err := io.ReadAll(io.LimitReader(reader, MaxImportBytes+1))
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "导入文件无法读取")
	}
	if len(content) > MaxImportBytes {
		return nil, limitError(fmt.Sprintf("导入文件不能超过 %d MB", MaxImportBytes>>20))
	}
	return content, nil
}
