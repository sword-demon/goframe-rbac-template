package policy

import (
	"context"
	"strconv"
	"sync"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
)

const SuperAdminRole = "super_admin"

const modelText = `
[request_definition]
r = sub, obj

[policy_definition]
p = sub, obj

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && keyMatch(r.obj, p.obj)
`

type Service struct {
	mu       sync.RWMutex
	enforcer *casbin.Enforcer
}

func New(ctx context.Context) (*Service, error) {
	m, err := model.NewModelFromString(modelText)
	if err != nil {
		return nil, gerror.Wrap(err, "load casbin model")
	}
	enforcer, err := casbin.NewEnforcer(m, NewAdapter(g.DB()))
	if err != nil {
		return nil, gerror.Wrap(err, "create casbin enforcer")
	}
	enforcer.EnableAutoSave(false)
	if err := enforcer.LoadPolicy(); err != nil {
		return nil, gerror.Wrap(err, "load casbin policy")
	}
	return &Service{enforcer: enforcer}, nil
}

func (s *Service) Enforce(ctx context.Context, userID int64, permissionCode string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	allowed, err := s.enforcer.Enforce(strconv.FormatInt(userID, 10), permissionCode)
	if err != nil {
		return false, gerror.Wrap(err, "casbin enforce")
	}
	return allowed, nil
}

func (s *Service) RolesForUser(ctx context.Context, userID int64) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	roles, err := s.enforcer.GetRolesForUser(strconv.FormatInt(userID, 10))
	if err != nil {
		return nil, gerror.Wrap(err, "get roles for user")
	}
	return roles, nil
}

func (s *Service) PermissionsForRole(ctx context.Context, roleCode string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	policies, err := s.enforcer.GetPermissionsForUser(roleCode)
	if err != nil {
		return nil, gerror.Wrap(err, "get permissions for role")
	}
	result := make([]string, 0, len(policies))
	for _, policy := range policies {
		if len(policy) >= 2 {
			result = append(result, policy[1])
		}
	}
	return result, nil
}

func (s *Service) HasRole(ctx context.Context, userID int64, roleCode string) (bool, error) {
	roles, err := s.RolesForUser(ctx, userID)
	if err != nil {
		return false, err
	}
	for _, role := range roles {
		if role == roleCode {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) UsersForRole(ctx context.Context, roleCode string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	users, err := s.enforcer.GetUsersForRole(roleCode)
	if err != nil {
		return nil, gerror.Wrap(err, "get users for role")
	}
	return users, nil
}

func (s *Service) ReplaceUserRoles(ctx context.Context, tx gdb.TX, userID int64, roles []string) error {
	subject := strconv.FormatInt(userID, 10)
	if _, err := tx.Model(dao.CasbinRule.Table()).
		Where(dao.CasbinRule.Columns().Ptype, "g").
		Where(dao.CasbinRule.Columns().V0, subject).
		Delete(); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		if role == "" {
			continue
		}
		if _, ok := seen[role]; ok {
			continue
		}
		seen[role] = struct{}{}
		if _, err := tx.Model(dao.CasbinRule.Table()).Data(do.CasbinRule{
			Ptype: "g",
			V0:    subject,
			V1:    role,
		}).Insert(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) EnsureUserRole(ctx context.Context, tx gdb.TX, userID int64, roleCode string) error {
	subject := strconv.FormatInt(userID, 10)
	count, err := tx.Model(dao.CasbinRule.Table()).
		Where(dao.CasbinRule.Columns().Ptype, "g").
		Where(dao.CasbinRule.Columns().V0, subject).
		Where(dao.CasbinRule.Columns().V1, roleCode).
		Count()
	if err != nil {
		return gerror.Wrap(err, "check seeded user role")
	}
	if count > 0 {
		return nil
	}
	_, err = tx.Model(dao.CasbinRule.Table()).Data(do.CasbinRule{
		Ptype: "g",
		V0:    subject,
		V1:    roleCode,
	}).Insert()
	return gerror.Wrap(err, "insert seeded user role")
}

func (s *Service) EnsureRolePermission(ctx context.Context, tx gdb.TX, roleCode, permissionCode string) error {
	count, err := tx.Model(dao.CasbinRule.Table()).
		Where(dao.CasbinRule.Columns().Ptype, "p").
		Where(dao.CasbinRule.Columns().V0, roleCode).
		Where(dao.CasbinRule.Columns().V1, permissionCode).
		Count()
	if err != nil {
		return gerror.Wrap(err, "check seeded role permission")
	}
	if count > 0 {
		return nil
	}
	_, err = tx.Model(dao.CasbinRule.Table()).Data(do.CasbinRule{
		Ptype: "p",
		V0:    roleCode,
		V1:    permissionCode,
	}).Insert()
	return gerror.Wrap(err, "insert seeded role permission")
}

func (s *Service) ReplaceRolePermissions(ctx context.Context, tx gdb.TX, roleCode string, permissionCodes []string) error {
	if _, err := tx.Model(dao.CasbinRule.Table()).
		Where(dao.CasbinRule.Columns().Ptype, "p").
		Where(dao.CasbinRule.Columns().V0, roleCode).
		Delete(); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(permissionCodes))
	for _, code := range permissionCodes {
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		if _, err := tx.Model(dao.CasbinRule.Table()).Data(do.CasbinRule{
			Ptype: "p",
			V0:    roleCode,
			V1:    code,
		}).Insert(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Reload(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.enforcer.LoadPolicy(); err != nil {
		return gerror.Wrap(err, "reload casbin policy")
	}
	return nil
}

// ReloadAfter applies persisted policy changes to the in-memory enforcer.
// The database change is already committed when this runs; a failure means
// the API should surface a potentially stale authorization state.
func (s *Service) ReloadAfter(ctx context.Context, operation string) error {
	if err := s.Reload(ctx); err != nil {
		return gerror.Wrapf(err, "reload policy after %s", operation)
	}
	return nil
}
