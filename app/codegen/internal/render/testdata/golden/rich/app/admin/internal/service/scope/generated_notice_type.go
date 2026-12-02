package scope

import (
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
)

func init() {
	if err := registerScope(Resource("notice_type"), resourceScope{
		table:            dao.SysNoticeType.Table(),
		idColumn:         dao.SysNoticeType.Columns().Id,
		selfColumn:       dao.SysNoticeType.Columns().CreatedBy,
		directDeptColumn: dao.SysNoticeType.Columns().DeptId,
	}); err != nil {
		panic(err)
	}
}
