package contract

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/aggregate"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refdata"
)

type View struct {
	Id                 int64                    `json:"id"`
	Name               string                   `json:"name"`
	Counterparty       string                   `json:"counterparty"`
	Amount             float64                  `json:"amount"`
	Status             int                      `json:"status"`
	ContractItem       []ContractItemView       `json:"contractItem"`
	ContractAttachment []ContractAttachmentView `json:"contractAttachment"`
	CreatedAt          string                   `json:"createdAt"`
}

type ListQuery struct {
	Name     string
	Status   *int
	Page     int
	PageSize int
}

type CreateInput struct {
	Name               string
	Counterparty       string
	Amount             float64
	Status             int
	ContractItem       []ContractItemInput
	ContractAttachment []ContractAttachmentInput
}

type UpdateInput struct {
	Name               string
	Counterparty       string
	Amount             float64
	Status             int
	ContractItem       []ContractItemInput
	ContractAttachment []ContractAttachmentInput
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) List(ctx context.Context, query ListQuery) (int, []View, error) {
	query.Page, query.PageSize = refdata.NormalizePage(query.Page, query.PageSize)
	model, err := s.scopedModel(ctx, query)
	if err != nil {
		return 0, nil, err
	}
	total, err := model.Count()
	if err != nil {
		return 0, nil, err
	}
	var rows []entity.SysContract
	if err = model.Page(query.Page, query.PageSize).
		OrderAsc(dao.SysContract.Columns().Id).
		Scan(&rows); err != nil {
		return 0, nil, err
	}
	unmask := canUnmask(ctx)
	views := make([]View, 0, len(rows))
	for _, row := range rows {
		views = append(views, toView(row))
	}
	if len(views) > 0 {
		ids := make([]int64, 0, len(views))
		for _, view := range views {
			ids = append(ids, view.Id)
		}
		contractItemRows, err := loadContractItem(ctx, ids)
		if err != nil {
			return 0, nil, err
		}
		contractAttachmentRows, err := loadContractAttachment(ctx, ids)
		if err != nil {
			return 0, nil, err
		}
		for i := range views {
			views[i].ContractItem = contractItemRows[views[i].Id]
			views[i].ContractAttachment = contractAttachmentRows[views[i].Id]
		}
	}
	if unmask && len(views) > 0 {
		s.recordSensitiveView(ctx, "list", len(views))
	}
	return total, views, nil
}

// scopedModel builds the query of the module: the caller's filters plus the
// actor's data scope. The list and the export share it, so an export sees
// exactly the rows the list would show.
func (s *Service) scopedModel(ctx context.Context, query ListQuery) (*gdb.Model, error) {
	model := dao.SysContract.Ctx(ctx)
	if keyword := strings.TrimSpace(query.Name); keyword != "" {
		model = model.Where("name LIKE ?", "%"+keyword+"%")
	}
	if query.Status != nil {
		model = model.Where(dao.SysContract.Columns().Status, *query.Status)
	}
	return model, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (int64, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Counterparty = strings.TrimSpace(input.Counterparty)
	if input.Name == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "合同名称不能为空")
	}
	if err := refdata.ValidateStatus(input.Status); err != nil {
		return 0, err
	}
	var id int64
	err := dao.SysContract.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		created, err := dao.SysContract.Ctx(ctx).Data(do.SysContract{
			Name:         input.Name,
			Counterparty: input.Counterparty,
			Amount:       input.Amount,
			Status:       input.Status,
		}).InsertAndGetId()
		if err != nil {
			if dberr.IsDuplicateKey(err) {
				return gerror.NewCode(consts.CodeConflict, "记录已存在")
			}
			return err
		}
		id = created
		summary, err := aggregate.Save(ctx, id, []aggregate.Child{
			childContractItem(ctx, id, input.ContractItem),
			childContractAttachment(ctx, id, input.ContractAttachment),
		})
		if err != nil {
			return err
		}
		if container.Audit != nil {
			container.Audit.RecordFor(ctx, "contract", "contract.create", id, summary)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Counterparty = strings.TrimSpace(input.Counterparty)
	if input.Name == "" {
		return gerror.NewCode(consts.CodeValidationFailed, "合同名称不能为空")
	}
	if err := refdata.ValidateStatus(input.Status); err != nil {
		return err
	}
	return dao.SysContract.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		data := do.SysContract{}
		data.Name = input.Name
		data.Counterparty = input.Counterparty
		data.Amount = input.Amount
		data.Status = input.Status
		if _, err := dao.SysContract.Ctx(ctx).
			Where(dao.SysContract.Columns().Id, id).
			Data(data).Update(); err != nil {
			if dberr.IsDuplicateKey(err) {
				return gerror.NewCode(consts.CodeConflict, "记录已存在")
			}
			return err
		}
		summary, err := aggregate.Save(ctx, id, []aggregate.Child{
			childContractItem(ctx, id, input.ContractItem),
			childContractAttachment(ctx, id, input.ContractAttachment),
		})
		if err != nil {
			return err
		}
		if container.Audit != nil {
			container.Audit.RecordFor(ctx, "contract", "contract.update", id, summary)
		}
		return nil
	})
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	return dao.SysContract.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := aggregate.DeleteChildren(ctx, id, []aggregate.Child{
			childContractItem(ctx, id, nil),
			childContractAttachment(ctx, id, nil),
		}); err != nil {
			return err
		}
		if _, err := dao.SysContract.Ctx(ctx).
			Where(dao.SysContract.Columns().Id, id).
			Delete(); err != nil {
			return err
		}
		if container.Audit != nil {
			container.Audit.RecordFor(ctx, "contract", "contract.delete", id, nil)
		}
		return nil
	})
}

func (s *Service) ensureExists(ctx context.Context, id int64) (*entity.SysContract, error) {
	var row entity.SysContract
	if err := dao.SysContract.Ctx(ctx).
		Where(dao.SysContract.Columns().Id, id).
		Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "记录不存在")
	}
	return &row, nil
}

func (s *Service) recordSensitiveView(ctx context.Context, view string, count int) {
	if container.Audit == nil {
		return
	}
	container.Audit.RecordFor(ctx, "contract", "contract.sensitive.view", 0, map[string]any{
		"scope": view,
		"count": count,
	})
}

func toView(row entity.SysContract) View {
	return View{
		Id:           row.Id,
		Name:         row.Name,
		Counterparty: row.Counterparty,
		Amount:       row.Amount,
		Status:       row.Status,
		CreatedAt:    refdata.CreatedAt(row.CreatedAt),
	}
}
