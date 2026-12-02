package dept

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
)

type Node struct {
	Id       int64   `json:"id"`
	ParentId int64   `json:"parentId"`
	Name     string  `json:"name"`
	Code     string  `json:"code"`
	Sort     int     `json:"sort"`
	Status   int     `json:"status"`
	Children []*Node `json:"children,omitempty"`
}

type CreateInput struct {
	ParentID int64
	Name     string
	Code     string
	Sort     int
	Status   int
}

type UpdateInput struct {
	Name   string
	Sort   int
	Status int
}

type Service struct {
	audit *audit.Service
}

func New(auditService *audit.Service) *Service {
	return &Service{audit: auditService}
}

func (s *Service) Tree(ctx context.Context) ([]*Node, error) {
	var rows []entity.SysDept
	if err := dao.SysDept.Ctx(ctx).OrderAsc(dao.SysDept.Columns().Sort).OrderAsc(dao.SysDept.Columns().Id).Scan(&rows); err != nil {
		return nil, err
	}
	nodes := make(map[int64]*Node, len(rows))
	for _, row := range rows {
		nodes[row.Id] = &Node{
			Id: row.Id, ParentId: row.ParentId, Name: row.Name, Code: row.Code, Sort: row.Sort, Status: row.Status,
		}
	}
	roots := make([]*Node, 0)
	for _, row := range rows {
		node := nodes[row.Id]
		if row.ParentId == 0 {
			roots = append(roots, node)
			continue
		}
		if parent, ok := nodes[row.ParentId]; ok {
			parent.Children = append(parent.Children, node)
		} else {
			roots = append(roots, node)
		}
	}
	return roots, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (int64, error) {
	if input.Name == "" || input.Code == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "部门名称和编码不能为空")
	}
	if input.ParentID != 0 {
		if err := s.ensureExists(ctx, input.ParentID); err != nil {
			return 0, err
		}
	}
	count, err := dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Code, input.Code).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(consts.CodeConflict, "部门编码已存在")
	}
	id, err := dao.SysDept.Ctx(ctx).Data(do.SysDept{
		ParentId: input.ParentID,
		Name:     input.Name,
		Code:     input.Code,
		Sort:     input.Sort,
		Status:   input.Status,
	}).InsertAndGetId()
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "部门编码已存在")
		}
		return 0, err
	}
	s.audit.RecordFor(ctx, "dept", "dept.create", id, nil)
	return id, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) error {
	if err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	if _, err := dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, id).Data(do.SysDept{
		Name:   input.Name,
		Sort:   input.Sort,
		Status: input.Status,
	}).Update(); err != nil {
		return err
	}
	s.audit.RecordFor(ctx, "dept", "dept.update", id, nil)
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	children, err := dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().ParentId, id).Count()
	if err != nil {
		return err
	}
	if children > 0 {
		return gerror.NewCode(consts.CodeConflict, "存在子部门，不能删除")
	}
	users, err := dao.SysUserDept.Ctx(ctx).Where(dao.SysUserDept.Columns().DeptId, id).Count()
	if err != nil {
		return err
	}
	if users > 0 {
		return gerror.NewCode(consts.CodeConflict, "部门下存在用户，不能删除")
	}
	if _, err = dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, id).Delete(); err != nil {
		return err
	}
	s.audit.RecordFor(ctx, "dept", "dept.delete", id, nil)
	return nil
}

func (s *Service) Move(ctx context.Context, id, parentID int64) error {
	if id == parentID {
		return gerror.NewCode(consts.CodeConflict, "不能移动到自身")
	}
	if err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	if parentID != 0 {
		if err := s.ensureExists(ctx, parentID); err != nil {
			return err
		}
		current := parentID
		for current != 0 {
			if current == id {
				return gerror.NewCode(consts.CodeConflict, "不能移动到自己的子部门")
			}
			var row entity.SysDept
			if err := dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, current).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if row.Id == 0 {
				break
			}
			current = row.ParentId
		}
	}
	if _, err := dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, id).Data(do.SysDept{ParentId: parentID}).Update(); err != nil {
		return err
	}
	s.audit.RecordFor(ctx, "dept", "dept.move", id, map[string]any{"parentId": parentID})
	return nil
}

// ResolveByNameOrID resolves a department by its id or by its unique name, so
// a spreadsheet can address a department either way. A name that matches
// several departments is rejected instead of picking one of them.
func ResolveByNameOrID(ctx context.Context, raw string) (int64, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "部门不能为空")
	}
	if id, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		var row entity.SysDept
		if err = dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		if row.Id == 0 {
			return 0, gerror.NewCode(consts.CodeNotFound, "部门不存在")
		}
		return row.Id, nil
	}
	var rows []entity.SysDept
	if err := dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Name, trimmed).Scan(&rows); err != nil {
		return 0, err
	}
	switch len(rows) {
	case 0:
		return 0, gerror.NewCode(consts.CodeNotFound, "部门不存在")
	case 1:
		return rows[0].Id, nil
	default:
		return 0, gerror.NewCode(consts.CodeConflict, "部门名称不唯一")
	}
}

func (s *Service) ensureExists(ctx context.Context, id int64) error {
	var row entity.SysDept
	if err := dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if row.Id == 0 {
		return gerror.NewCode(consts.CodeNotFound, "部门不存在")
	}
	return nil
}
