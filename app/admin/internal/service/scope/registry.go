package scope

import (
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

// registerScope adds a data-scope descriptor for a generated module. It is
// called from init before the server starts, so the map needs no lock.
func registerScope(resource Resource, descriptor resourceScope) error {
	if _, exists := resourceScopes[resource]; exists {
		return gerror.NewCode(consts.CodeInternalError, "数据范围资源重复登记: "+string(resource))
	}
	resourceScopes[resource] = descriptor
	return nil
}

func lookupScope(resource Resource) (resourceScope, bool) {
	descriptor, ok := resourceScopes[resource]
	return descriptor, ok
}
