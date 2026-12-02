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
)

// ContractItemInput is one ContractItem row of a master create or update
// request. The foreign key is filled from the master and never accepted.
type ContractItemInput struct {
	Id    int64
	Name  string
	Qty   int
	Price float64
	Sort  int
}

// ContractItemView is one ContractItem row read back with its master.
type ContractItemView struct {
	Id    int64   `json:"id"`
	Name  string  `json:"name"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
	Sort  int     `json:"sort"`
}

// childContractItem assembles the child table for aggregate.Save. The
// returned rows carry the foreign key, so the caller never sets it.
func childContractItem(ctx context.Context, masterID int64, rows []ContractItemInput) aggregate.Child {
	return aggregate.Child{
		Detail: aggregate.Detail{Table: dao.SysContractItem.Table(), ForeignKey: dao.SysContractItem.Columns().ContractId},
		Model:  dao.SysContractItem.Ctx(ctx),
		Rows: func(masterID int64) ([]aggregate.Row, error) {
			return childContractItemRows(masterID, rows)
		},
	}
}

func childContractItemRows(masterID int64, rows []ContractItemInput) ([]aggregate.Row, error) {
	result := make([]aggregate.Row, 0, len(rows))
	for _, row := range rows {
		row.Name = strings.TrimSpace(row.Name)
		if row.Name == "" {
			return nil, gerror.NewCode(consts.CodeValidationFailed, "名称不能为空")
		}
		data := do.SysContractItem{
			ContractId: masterID,
			Name:       row.Name,
			Qty:        row.Qty,
			Price:      row.Price,
			Sort:       row.Sort,
		}
		result = append(result, aggregate.Row{ID: row.Id, Data: data})
	}
	return result, nil
}

// loadContractItem reads the ContractItem rows of one page of masters,
// keyed by master id, in the order the tabs show them.
func loadContractItem(ctx context.Context, masterIDs []int64) (map[int64][]ContractItemView, error) {
	var rows []entity.SysContractItem
	if err := dao.SysContractItem.Ctx(ctx).
		WhereIn(dao.SysContractItem.Columns().ContractId, masterIDs).
		OrderAsc(dao.SysContractItem.Columns().Sort).
		OrderAsc(dao.SysContractItem.Columns().Id).
		Scan(&rows); err != nil {
		return nil, err
	}
	grouped := make(map[int64][]ContractItemView, len(masterIDs))
	for _, row := range rows {
		masterID := row.ContractId
		grouped[masterID] = append(grouped[masterID], toContractItemView(row))
	}
	return grouped, nil
}

func toContractItemView(row entity.SysContractItem) ContractItemView {
	return ContractItemView{
		Id:    row.Id,
		Name:  row.Name,
		Qty:   row.Qty,
		Price: row.Price,
		Sort:  row.Sort,
	}
}
