package scope

import (
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
)

func init() {
	if err := registerScope(Resource("contact"), resourceScope{
		table:            dao.SysContact.Table(),
		idColumn:         dao.SysContact.Columns().Id,
		selfColumn:       dao.SysContact.Columns().CreatedBy,
		directDeptColumn: dao.SysContact.Columns().DeptId,
	}); err != nil {
		panic(err)
	}
}
