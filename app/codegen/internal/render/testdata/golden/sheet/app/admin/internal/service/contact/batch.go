package contact

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/batch"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refdata"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/scope"
)

// batchScope returns the module's model narrowed to the actor's data scope, so
// a batch can only touch the rows the actor may see. A row outside the scope
// looks the same as a missing row.
func (s *Service) batchScope(ctx context.Context) (*gdb.Model, error) {
	model := dao.SysContact.Ctx(ctx)
	if container.Scope != nil {
		scoped, err := container.Scope.Apply(ctx, model, scope.Resource("contact"))
		if err != nil {
			return nil, err
		}
		model = scoped
	}
	return model, nil
}

// batchRowExists reports whether id is a row the actor may operate on.
func (s *Service) batchRowExists(ctx context.Context, id int64) error {
	model, err := s.batchScope(ctx)
	if err != nil {
		return err
	}
	count, err := model.Where(dao.SysContact.Columns().Id, id).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return gerror.NewCode(consts.CodeNotFound, "记录不存在")
	}
	return nil
}

// BatchDelete deletes every id. The whole batch runs in one transaction and
// reuses the single-row delete rule, so a tree node that still has children
// rolls the batch back.
func (s *Service) BatchDelete(ctx context.Context, ids []int64) (int, error) {
	return batch.Run(ctx, g.DB(), batch.Request{
		IDs:      ids,
		Resource: "contact",
		Action:   "contact.batch_delete",
		Audit:    true,
		Apply: func(ctx context.Context, id int64) error {
			if err := s.batchRowExists(ctx, id); err != nil {
				return err
			}
			if _, err := dao.SysContact.Ctx(ctx).
				Where(dao.SysContact.Columns().Id, id).
				Delete(); err != nil {
				return err
			}
			return nil
		},
	})
}

// BatchUpdate sets status on every id. The value must be one of
// the field's options, and the whole batch runs in one transaction.
func (s *Service) BatchUpdate(ctx context.Context, ids []int64, value int) (int, error) {
	if err := refdata.ValidateStatus(value); err != nil {
		return 0, err
	}
	return batch.Run(ctx, g.DB(), batch.Request{
		IDs:      ids,
		Resource: "contact",
		Action:   "contact.batch_update",
		Audit:    true,
		Apply: func(ctx context.Context, id int64) error {
			if err := s.batchRowExists(ctx, id); err != nil {
				return err
			}
			if _, err := dao.SysContact.Ctx(ctx).
				Where(dao.SysContact.Columns().Id, id).
				Data(do.SysContact{Status: value}).
				Update(); err != nil {
				return err
			}
			return nil
		},
	})
}
