package policy

import (
	"context"
	"fmt"

	"github.com/casbin/casbin/v2/model"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
)

// Adapter persists Casbin policies in the casbin_rule table.
type Adapter struct {
	db gdb.DB
}

func NewAdapter(db gdb.DB) *Adapter {
	return &Adapter{db: db}
}

func (a *Adapter) LoadPolicy(m model.Model) error {
	var rows []entity.CasbinRule
	if err := a.db.Model(dao.CasbinRule.Table()).OrderAsc(dao.CasbinRule.Columns().Id).Scan(&rows); err != nil {
		return err
	}
	for _, row := range rows {
		rule := []string{row.V0, row.V1, row.V2, row.V3, row.V4, row.V5}
		for len(rule) > 0 && rule[len(rule)-1] == "" {
			rule = rule[:len(rule)-1]
		}
		if err := m.AddPolicy(row.Ptype, row.Ptype, rule); err != nil {
			return err
		}
	}
	return nil
}

func (a *Adapter) SavePolicy(m model.Model) error {
	ctx := context.Background()
	return a.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(dao.CasbinRule.Table()).Delete(); err != nil {
			return err
		}
		for _, ptype := range []string{"p", "g"} {
			section := m[ptype]
			if section == nil {
				continue
			}
			for _, policy := range section[ptype].Policy {
				if err := insertRule(ctx, tx, ptype, policy); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (a *Adapter) AddPolicy(sec string, ptype string, rule []string) error {
	return insertRule(context.Background(), a.db, ptype, rule)
}

func (a *Adapter) RemovePolicy(sec string, ptype string, rule []string) error {
	query := a.db.Model(dao.CasbinRule.Table()).Where(dao.CasbinRule.Columns().Ptype, ptype)
	for i, value := range rule {
		if value != "" {
			query = query.Where(fmt.Sprintf("v%d", i), value)
		}
	}
	_, err := query.Delete()
	return err
}

func (a *Adapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error {
	query := a.db.Model(dao.CasbinRule.Table()).Where(dao.CasbinRule.Columns().Ptype, ptype)
	for i, value := range fieldValues {
		if value != "" {
			query = query.Where(fmt.Sprintf("v%d", fieldIndex+i), value)
		}
	}
	_, err := query.Delete()
	return err
}

type modeler interface {
	Model(tableNameQueryOrStruct ...any) *gdb.Model
}

func insertRule(ctx context.Context, db modeler, ptype string, rule []string) error {
	data := do.CasbinRule{Ptype: ptype}
	values := []string{"", "", "", "", "", ""}
	copy(values, rule)
	data.V0 = values[0]
	data.V1 = values[1]
	data.V2 = values[2]
	data.V3 = values[3]
	data.V4 = values[4]
	data.V5 = values[5]
	if _, err := db.Model(dao.CasbinRule.Table()).Data(data).Insert(); err != nil {
		return gerror.Wrap(err, "insert casbin policy")
	}
	return nil
}
