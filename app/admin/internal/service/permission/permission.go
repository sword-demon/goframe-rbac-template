package permission

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/policy"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

type Node struct {
	Id        int64   `json:"id"`
	ParentId  int64   `json:"parentId"`
	Type      string  `json:"type"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Path      string  `json:"path"`
	Component string  `json:"component"`
	Icon      string  `json:"icon"`
	Sort      int     `json:"sort"`
	Visible   int     `json:"visible"`
	Status    int     `json:"status"`
	Children  []*Node `json:"children,omitempty"`
}

type CreateInput struct {
	ParentID  int64
	Type      string
	Code      string
	Name      string
	Path      string
	Component string
	Icon      string
	Sort      int
	Visible   int
	Status    int
}

type UpdateInput struct {
	ParentID  int64
	Type      string
	Code      string
	Name      string
	Path      string
	Component string
	Icon      string
	Sort      int
	Visible   int
	Status    int
}

type Service struct {
	policy *policy.Service
	audit  *audit.Service
}

func New(policyService *policy.Service, auditService *audit.Service) *Service {
	return &Service{policy: policyService, audit: auditService}
}

func (s *Service) Tree(ctx context.Context) ([]*Node, error) {
	var rows []entity.SysPermission
	if err := dao.SysPermission.Ctx(ctx).
		OrderAsc(dao.SysPermission.Columns().Sort).
		OrderAsc(dao.SysPermission.Columns().Id).
		Scan(&rows); err != nil {
		return nil, err
	}
	return buildTree(rows), nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (int64, error) {
	if err := authz.RequireSuperAdmin(ctx); err != nil {
		return 0, err
	}
	if input.Name == "" || input.Code == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "名称和权限码不能为空")
	}
	if !validType(input.Type) {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "非法权限类型")
	}
	if input.ParentID != 0 {
		if err := s.ensureExists(ctx, input.ParentID); err != nil {
			return 0, err
		}
	}
	count, err := dao.SysPermission.Ctx(ctx).Where(dao.SysPermission.Columns().Code, input.Code).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(consts.CodeConflict, "权限码已存在")
	}
	id, err := dao.SysPermission.Ctx(ctx).Data(do.SysPermission{
		ParentId: input.ParentID, Type: input.Type, Code: input.Code, Name: input.Name,
		Path: input.Path, Component: input.Component, Icon: input.Icon,
		Sort: input.Sort, Visible: input.Visible, Status: input.Status,
	}).InsertAndGetId()
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "权限码已存在")
		}
		return 0, err
	}
	s.record(ctx, "permission.create", id, nil)
	return id, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) error {
	if err := authz.RequireSuperAdmin(ctx); err != nil {
		return err
	}
	var row entity.SysPermission
	if err := dao.SysPermission.Ctx(ctx).Where(dao.SysPermission.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if row.Id == 0 {
		return gerror.NewCode(consts.CodeNotFound, "权限不存在")
	}
	if input.Code != "" && input.Code != row.Code {
		return gerror.NewCode(consts.CodeConflict, "权限码不可修改")
	}
	if !validType(input.Type) {
		return gerror.NewCode(consts.CodeValidationFailed, "非法权限类型")
	}
	if input.ParentID == id {
		return gerror.NewCode(consts.CodeConflict, "不能把权限移动到自身")
	}
	if input.ParentID != 0 {
		if err := s.ensureExists(ctx, input.ParentID); err != nil {
			return err
		}
	}
	if _, err := dao.SysPermission.Ctx(ctx).Where(dao.SysPermission.Columns().Id, id).Data(do.SysPermission{
		ParentId: input.ParentID, Type: input.Type, Name: input.Name,
		Path: input.Path, Component: input.Component, Icon: input.Icon,
		Sort: input.Sort, Visible: input.Visible, Status: input.Status,
	}).Update(); err != nil {
		return err
	}
	s.record(ctx, "permission.update", id, nil)
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := authz.RequireSuperAdmin(ctx); err != nil {
		return err
	}
	var row entity.SysPermission
	if err := dao.SysPermission.Ctx(ctx).Where(dao.SysPermission.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if row.Id == 0 {
		return gerror.NewCode(consts.CodeNotFound, "权限不存在")
	}
	children, err := dao.SysPermission.Ctx(ctx).Where(dao.SysPermission.Columns().ParentId, id).Count()
	if err != nil {
		return err
	}
	if children > 0 {
		return gerror.NewCode(consts.CodeConflict, "存在子权限，不能删除")
	}
	grants, err := dao.CasbinRule.Ctx(ctx).
		Where(dao.CasbinRule.Columns().Ptype, "p").
		Where(dao.CasbinRule.Columns().V1, row.Code).
		Count()
	if err != nil {
		return err
	}
	if grants > 0 {
		return gerror.NewCode(consts.CodeConflict, "权限仍被角色使用，不能删除")
	}
	if _, err = dao.SysPermission.Ctx(ctx).Where(dao.SysPermission.Columns().Id, id).Delete(); err != nil {
		return err
	}
	s.record(ctx, "permission.delete", id, nil)
	return nil
}

func (s *Service) MenusForUser(ctx context.Context, userID int64) ([]*Node, error) {
	roles, err := s.policy.RolesForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	superAdmin := false
	allowed := make(map[string]struct{})
	for _, role := range roles {
		if role == policy.SuperAdminRole {
			superAdmin = true
			continue
		}
		codes, err := s.policy.PermissionsForRole(ctx, role)
		if err != nil {
			return nil, err
		}
		for _, code := range codes {
			allowed[code] = struct{}{}
		}
	}
	var menus []entity.SysPermission
	if err := dao.SysPermission.Ctx(ctx).
		Where(dao.SysPermission.Columns().Type, "menu").
		Where(dao.SysPermission.Columns().Status, 1).
		OrderAsc(dao.SysPermission.Columns().Sort).
		OrderAsc(dao.SysPermission.Columns().Id).
		Scan(&menus); err != nil {
		return nil, err
	}
	byID := make(map[int64]entity.SysPermission, len(menus))
	byCode := make(map[string]entity.SysPermission, len(menus))
	for _, menu := range menus {
		byID[menu.Id] = menu
		byCode[menu.Code] = menu
	}
	selected := make(map[int64]struct{})
	if superAdmin {
		for _, menu := range menus {
			if menu.Visible == 1 {
				selected[menu.Id] = struct{}{}
			}
		}
	} else {
		for code := range allowed {
			menu, ok := byCode[code]
			if !ok {
				continue
			}
			for {
				selected[menu.Id] = struct{}{}
				if menu.ParentId == 0 {
					break
				}
				parent, ok := byID[menu.ParentId]
				if !ok {
					break
				}
				menu = parent
			}
		}
	}
	filtered := make([]entity.SysPermission, 0, len(selected))
	for _, menu := range menus {
		if _, ok := selected[menu.Id]; ok {
			filtered = append(filtered, menu)
		}
	}
	return buildTree(filtered), nil
}

func (s *Service) ensureExists(ctx context.Context, id int64) error {
	var row entity.SysPermission
	if err := dao.SysPermission.Ctx(ctx).Where(dao.SysPermission.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if row.Id == 0 {
		return gerror.NewCode(consts.CodeNotFound, "父权限不存在")
	}
	return nil
}

func (s *Service) record(ctx context.Context, action string, id int64, detail any) {
	actor, _ := reqctx.UserFrom(ctx)
	if actor == nil || s.audit == nil {
		return
	}
	_ = s.audit.Record(ctx, audit.Event{
		ActorID:       actor.ID,
		ActorUsername: actor.Username,
		Action:        action,
		Resource:      "permission",
		ResourceID:    strconv.FormatInt(id, 10),
		Result:        "success",
		Detail:        detail,
	})
}

func validType(value string) bool {
	return value == "menu" || value == "button" || value == "api"
}

func buildTree(rows []entity.SysPermission) []*Node {
	nodes := make(map[int64]*Node, len(rows))
	for _, row := range rows {
		nodes[row.Id] = &Node{
			Id: row.Id, ParentId: row.ParentId, Type: row.Type, Code: row.Code, Name: row.Name,
			Path: row.Path, Component: row.Component, Icon: row.Icon,
			Sort: row.Sort, Visible: row.Visible, Status: row.Status,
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
	return roots
}
