package contract

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"strings"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/aggregate"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/mask"
)

// ContractAttachmentInput is one ContractAttachment row of a master create or update
// request. The foreign key is filled from the master and never accepted.
type ContractAttachmentInput struct {
	Id       int64
	FileName string
	Phone    string
}

// ContractAttachmentView is one ContractAttachment row read back with its master.
type ContractAttachmentView struct {
	Id       int64  `json:"id"`
	FileName string `json:"fileName"`
	Phone    string `json:"phone"`
}

// childContractAttachment assembles the child table for aggregate.Save. The
// returned rows carry the foreign key, so the caller never sets it.
func childContractAttachment(ctx context.Context, masterID int64, rows []ContractAttachmentInput) aggregate.Child {
	return aggregate.Child{
		Detail: aggregate.Detail{Table: dao.SysContractAttachment.Table(), ForeignKey: dao.SysContractAttachment.Columns().ContractId},
		Model:  dao.SysContractAttachment.Ctx(ctx),
		Rows: func(masterID int64) ([]aggregate.Row, error) {
			return childContractAttachmentRows(masterID, rows)
		},
	}
}

func childContractAttachmentRows(masterID int64, rows []ContractAttachmentInput) ([]aggregate.Row, error) {
	result := make([]aggregate.Row, 0, len(rows))
	for _, row := range rows {
		row.FileName = strings.TrimSpace(row.FileName)
		row.Phone = strings.TrimSpace(row.Phone)
		if row.FileName == "" {
			return nil, gerror.NewCode(consts.CodeValidationFailed, "文件名不能为空")
		}
		data := do.SysContractAttachment{
			ContractId: masterID,
			FileName:   row.FileName,
			// An empty masked value keeps the stored plaintext on update; a new
			// row stores the empty string, exactly as single-table create does.
			Phone: row.Phone,
		}
		if row.Id != 0 {
			if row.Phone == "" {
				data.Phone = nil
			}
		}
		result = append(result, aggregate.Row{ID: row.Id, Data: data})
	}
	return result, nil
}

// loadContractAttachment reads the ContractAttachment rows of one page of masters,
// keyed by master id, in the order the tabs show them.
func loadContractAttachment(ctx context.Context, masterIDs []int64) (map[int64][]ContractAttachmentView, error) {
	var rows []entity.SysContractAttachment
	if err := dao.SysContractAttachment.Ctx(ctx).
		WhereIn(dao.SysContractAttachment.Columns().ContractId, masterIDs).
		OrderAsc(dao.SysContractAttachment.Columns().Id).
		Scan(&rows); err != nil {
		return nil, err
	}
	unmask := canUnmask(ctx)
	grouped := make(map[int64][]ContractAttachmentView, len(masterIDs))
	for _, row := range rows {
		masterID := row.ContractId
		grouped[masterID] = append(grouped[masterID], toContractAttachmentView(row, unmask))
	}
	return grouped, nil
}

func toContractAttachmentView(row entity.SysContractAttachment, unmask bool) ContractAttachmentView {
	Phone := row.Phone
	if !unmask {
		Phone = mask.Phone(Phone)
	}
	return ContractAttachmentView{
		Id:       row.Id,
		FileName: row.FileName,
		Phone:    Phone,
	}
}

func canUnmask(ctx context.Context) bool {
	allowed, err := authz.Can(ctx, "sensitive:view")
	return err == nil && allowed
}
