// Package refdata holds helpers shared by the v1.1 reference-data services
// (dictionary, config, rank, post): paging bounds, status validation, the
// bool/int column convention, and entity timestamp formatting.
package refdata

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

// NormalizePage clamps paging input to the documented defaults and maximum.
func NormalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

// ValidateStatus accepts only the enabled/disabled column convention.
func ValidateStatus(status int) error {
	if status != 0 && status != 1 {
		return gerror.NewCode(consts.CodeValidationFailed, "非法状态")
	}
	return nil
}

// BoolInt maps a boolean to the 0/1 column convention.
func BoolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// CreatedAt renders an optional timestamp for a JSON view.
func CreatedAt(value *gtime.Time) string {
	if value == nil {
		return ""
	}
	return value.String()
}
