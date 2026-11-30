package user

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/auth"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/mask"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/policy"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/scope"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/token"
)

type ListQuery struct {
	Keyword  string
	Status   *int
	Page     int
	PageSize int
}

type PostView struct {
	Id   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type View struct {
	Id                 int64      `json:"id"`
	Username           string     `json:"username"`
	Nickname           string     `json:"nickname"`
	Email              string     `json:"email"`
	Phone              string     `json:"phone"`
	IdCard             string     `json:"idCard"`
	BankCard           string     `json:"bankCard"`
	Address            string     `json:"address"`
	Status             int        `json:"status"`
	MustChangePassword bool       `json:"mustChangePassword"`
	Roles              []string   `json:"roles"`
	DeptIDs            []int64    `json:"deptIds"`
	RankID             int64      `json:"rankId"`
	RankName           string     `json:"rankName"`
	PostIDs            []int64    `json:"postIds"`
	Posts              []PostView `json:"posts"`
	CreatedAt          string     `json:"createdAt"`
}

type CreateInput struct {
	Username string
	Password string
	Nickname string
	Email    string
	Phone    string
	IdCard   string
	BankCard string
	Address  string
	Roles    []string
	DeptIDs  []int64
	RankID   int64
	PostIDs  []int64
}

type UpdateInput struct {
	Nickname *string
	Email    *string
	Phone    *string
	IdCard   *string
	BankCard *string
	Address  *string
	RankID   *int64
	PostIDs  *[]int64
}

type Service struct {
	policy *policy.Service
	scope  *scope.Service
	audit  *audit.Service
	tokens *token.Service
}

func New(policyService *policy.Service, scopeService *scope.Service, auditService *audit.Service, tokenService *token.Service) *Service {
	return &Service{policy: policyService, scope: scopeService, audit: auditService, tokens: tokenService}
}

func (s *Service) List(ctx context.Context, query ListQuery) (int, []View, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}
	if query.PageSize > 100 {
		query.PageSize = 100
	}
	unmask := s.canUnmask(ctx)
	model := dao.SysUser.Ctx(ctx)
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		if unmask {
			model = model.Where("(username LIKE ? OR nickname LIKE ? OR email LIKE ? OR phone LIKE ?)", like, like, like, like)
		} else {
			model = model.Where("(username LIKE ? OR nickname LIKE ?)", like, like)
		}
	}
	if query.Status != nil {
		model = model.Where(dao.SysUser.Columns().Status, *query.Status)
	}
	scoped, err := s.scope.Apply(ctx, model, scope.ResourceUser)
	if err != nil {
		return 0, nil, err
	}
	total, err := scoped.Count()
	if err != nil {
		return 0, nil, err
	}
	var rows []entity.SysUser
	if err = scoped.Page(query.Page, query.PageSize).OrderDesc(dao.SysUser.Columns().Id).Scan(&rows); err != nil {
		return 0, nil, err
	}
	views := make([]View, 0, len(rows))
	for i := range rows {
		view, err := s.toView(ctx, &rows[i], unmask)
		if err != nil {
			return 0, nil, err
		}
		views = append(views, view)
	}
	if unmask && len(views) > 0 {
		s.recordSensitiveView(ctx, "user", "", map[string]any{"scope": "list", "count": len(views)})
	}
	return total, views, nil
}

func (s *Service) Get(ctx context.Context, id int64) (*View, error) {
	row, err := s.getScoped(ctx, id)
	if err != nil {
		return nil, err
	}
	unmask := s.canUnmask(ctx)
	view, err := s.toView(ctx, row, unmask)
	if err != nil {
		return nil, err
	}
	if unmask {
		s.recordSensitiveView(ctx, "user", g.NewVar(row.Id).String(), map[string]any{"userId": row.Id})
	}
	return &view, nil
}

func (s *Service) getScoped(ctx context.Context, id int64) (*entity.SysUser, error) {
	model := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, id)
	scoped, err := s.scope.Apply(ctx, model, scope.ResourceUser)
	if err != nil {
		return nil, err
	}
	var row entity.SysUser
	if err = scoped.Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "用户不存在")
	}
	return &row, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (int64, error) {
	if len(input.Roles) > 0 {
		if err := authz.RequireSuperAdmin(ctx); err != nil {
			return 0, err
		}
	}
	if err := s.ensureDeptScope(ctx, input.DeptIDs); err != nil {
		return 0, err
	}
	if len([]rune(input.Password)) < 12 {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "密码至少 12 位")
	}
	if strings.TrimSpace(input.Username) == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "用户名不能为空")
	}
	if err := s.ensureRoles(ctx, input.Roles); err != nil {
		return 0, err
	}
	if err := s.ensureDepts(ctx, input.DeptIDs); err != nil {
		return 0, err
	}
	if err := s.ensureRankAssignable(ctx, input.RankID, 0); err != nil {
		return 0, err
	}
	postIDs, err := s.ensurePostsAssignable(ctx, input.PostIDs, nil)
	if err != nil {
		return 0, err
	}
	count, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Username, input.Username).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(consts.CodeConflict, "用户名已存在")
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		return 0, err
	}
	var userID int64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		userID, err = tx.Model(dao.SysUser.Table()).Data(do.SysUser{
			Username:           input.Username,
			PasswordHash:       hash,
			Nickname:           input.Nickname,
			Email:              input.Email,
			Phone:              input.Phone,
			IdCard:             input.IdCard,
			BankCard:           input.BankCard,
			Address:            input.Address,
			Status:             1,
			RankId:             input.RankID,
			MustChangePassword: 1,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		for _, deptID := range input.DeptIDs {
			if _, err = tx.Model(dao.SysUserDept.Table()).Data(do.SysUserDept{UserId: userID, DeptId: deptID}).Insert(); err != nil {
				return err
			}
		}
		for _, postID := range postIDs {
			if _, err = tx.Model(dao.SysUserPost.Table()).Data(do.SysUserPost{UserId: userID, PostId: postID}).Insert(); err != nil {
				return err
			}
		}
		return s.policy.ReplaceUserRoles(ctx, tx, userID, input.Roles)
	})
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "用户名已存在")
		}
		return 0, err
	}
	if err := s.policy.ReloadAfter(ctx, "user create"); err != nil {
		return 0, err
	}
	s.recordChange(ctx, "user.create", userID, map[string]any{"rankId": input.RankID, "postIds": postIDs})
	return userID, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) error {
	current, err := s.getScoped(ctx, id)
	if err != nil {
		return err
	}
	profileChanged := anySet(input.Nickname, input.Email, input.Phone, input.IdCard, input.BankCard, input.Address)
	if !profileChanged && input.RankID == nil && input.PostIDs == nil {
		return gerror.NewCode(consts.CodeValidationFailed, "没有可更新的字段")
	}
	if input.RankID != nil {
		if err = s.ensureRankAssignable(ctx, *input.RankID, current.RankId); err != nil {
			return err
		}
	}
	var (
		postIDs      []int64
		postsChanged bool
	)
	if input.PostIDs != nil {
		currentPosts, postErr := s.currentPostIDs(ctx, id)
		if postErr != nil {
			return postErr
		}
		postIDs, err = s.ensurePostsAssignable(ctx, *input.PostIDs, currentPosts)
		if err != nil {
			return err
		}
		postsChanged = !samePostIDs(currentPosts, postIDs)
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if profileChanged || input.RankID != nil {
			data := do.SysUser{
				Nickname: deref(input.Nickname),
				Email:    deref(input.Email),
				Phone:    deref(input.Phone),
				IdCard:   deref(input.IdCard),
				BankCard: deref(input.BankCard),
				Address:  deref(input.Address),
			}
			if input.RankID != nil {
				data.RankId = *input.RankID
			}
			if _, err := tx.Model(dao.SysUser.Table()).
				Where(dao.SysUser.Columns().Id, id).
				Data(data).
				Update(); err != nil {
				return err
			}
		}
		if postsChanged {
			if _, err := tx.Model(dao.SysUserPost.Table()).
				Where(dao.SysUserPost.Columns().UserId, id).
				Delete(); err != nil {
				return err
			}
			for _, postID := range postIDs {
				if _, err := tx.Model(dao.SysUserPost.Table()).Data(do.SysUserPost{
					UserId: id,
					PostId: postID,
				}).Insert(); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if profileChanged {
		s.recordChange(ctx, "user.update", id, nil)
	}
	if input.RankID != nil && *input.RankID != current.RankId {
		s.recordChange(ctx, "user.rank", id, map[string]any{"rankId": *input.RankID})
	}
	if postsChanged {
		s.recordChange(ctx, "user.posts", id, map[string]any{"postIds": postIDs})
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if current, ok := reqctx.UserFrom(ctx); ok && current.ID == id {
		return gerror.NewCode(consts.CodeConflict, "不能删除自己")
	}
	if _, err := s.getScoped(ctx, id); err != nil {
		return err
	}
	roles, err := s.policy.RolesForUser(ctx, id)
	if err != nil {
		return err
	}
	for _, role := range roles {
		if role == policy.SuperAdminRole {
			users, err := s.policy.UsersForRole(ctx, policy.SuperAdminRole)
			if err != nil {
				return err
			}
			if len(users) <= 1 {
				return gerror.NewCode(consts.CodeConflict, "不能删除最后一个超级管理员")
			}
		}
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(dao.SysUserDept.Table()).Where(dao.SysUserDept.Columns().UserId, id).Delete(); err != nil {
			return err
		}
		if _, err := tx.Model(dao.SysUserPost.Table()).Where(dao.SysUserPost.Columns().UserId, id).Delete(); err != nil {
			return err
		}
		if err := s.policy.ReplaceUserRoles(ctx, tx, id, nil); err != nil {
			return err
		}
		_, err := tx.Model(dao.SysUser.Table()).Where(dao.SysUser.Columns().Id, id).Delete()
		return err
	})
	if err != nil {
		return err
	}
	_ = s.tokens.RevokeAllForUser(ctx, id)
	if err := s.policy.ReloadAfter(ctx, "user delete"); err != nil {
		return err
	}
	s.recordChange(ctx, "user.delete", id, nil)
	return nil
}

func (s *Service) SetStatus(ctx context.Context, id int64, status int) error {
	if current, ok := reqctx.UserFrom(ctx); ok && current.ID == id && status != 1 {
		return gerror.NewCode(consts.CodeConflict, "不能禁用自己")
	}
	if _, err := s.getScoped(ctx, id); err != nil {
		return err
	}
	if status != 0 && status != 1 {
		return gerror.NewCode(consts.CodeValidationFailed, "非法状态")
	}
	if _, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, id).Data(do.SysUser{Status: status}).Update(); err != nil {
		return err
	}
	if status == 0 {
		_ = s.tokens.RevokeAllForUser(ctx, id)
	}
	s.recordChange(ctx, "user.status", id, map[string]any{"status": status})
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, id int64, password string) error {
	if _, err := s.getScoped(ctx, id); err != nil {
		return err
	}
	if len([]rune(password)) < 12 {
		return gerror.NewCode(consts.CodeValidationFailed, "密码至少 12 位")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	if _, err = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, id).Data(do.SysUser{
		PasswordHash:       hash,
		MustChangePassword: 1,
		FailedLoginCount:   0,
		LockedUntil:        gtime.NewFromTime(time.Now().UTC().Add(-time.Minute)),
	}).Update(); err != nil {
		return err
	}
	_ = s.tokens.RevokeAllForUser(ctx, id)
	s.recordChange(ctx, "user.password.reset", id, nil)
	return nil
}

func (s *Service) SetRoles(ctx context.Context, id int64, roles []string) error {
	if err := authz.RequireSuperAdmin(ctx); err != nil {
		return err
	}
	if err := s.ensureRoles(ctx, roles); err != nil {
		return err
	}
	if current, ok := reqctx.UserFrom(ctx); ok && current.ID == id {
		hasSuper := false
		for _, role := range roles {
			if role == policy.SuperAdminRole {
				hasSuper = true
			}
		}
		if !hasSuper {
			users, err := s.policy.UsersForRole(ctx, policy.SuperAdminRole)
			if err != nil {
				return err
			}
			if len(users) <= 1 {
				return gerror.NewCode(consts.CodeConflict, "不能移除最后一个超级管理员")
			}
		}
	}
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		return s.policy.ReplaceUserRoles(ctx, tx, id, roles)
	})
	if err != nil {
		return err
	}
	if err := s.policy.ReloadAfter(ctx, "user roles"); err != nil {
		return err
	}
	s.recordChange(ctx, "user.roles", id, map[string]any{"roles": roles})
	return nil
}

func (s *Service) SetDepts(ctx context.Context, id int64, deptIDs []int64) error {
	if _, err := s.getScoped(ctx, id); err != nil {
		return err
	}
	if err := s.ensureDeptScope(ctx, deptIDs); err != nil {
		return err
	}
	if err := s.ensureDepts(ctx, deptIDs); err != nil {
		return err
	}
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(dao.SysUserDept.Table()).Where(dao.SysUserDept.Columns().UserId, id).Delete(); err != nil {
			return err
		}
		for _, deptID := range deptIDs {
			if _, err := tx.Model(dao.SysUserDept.Table()).Data(do.SysUserDept{UserId: id, DeptId: deptID}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.recordChange(ctx, "user.depts", id, map[string]any{"deptIds": deptIDs})
	return nil
}

func (s *Service) toView(ctx context.Context, row *entity.SysUser, unmask bool) (View, error) {
	roles, err := s.policy.RolesForUser(ctx, row.Id)
	if err != nil {
		return View{}, err
	}
	var depts []entity.SysUserDept
	if err = dao.SysUserDept.Ctx(ctx).Where(dao.SysUserDept.Columns().UserId, row.Id).Scan(&depts); err != nil {
		return View{}, err
	}
	deptIDs := make([]int64, 0, len(depts))
	for _, dept := range depts {
		deptIDs = append(deptIDs, dept.DeptId)
	}
	rankName := ""
	if row.RankId > 0 {
		var rank entity.SysRank
		if err = dao.SysRank.Ctx(ctx).Where(dao.SysRank.Columns().Id, row.RankId).Scan(&rank); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return View{}, err
		}
		rankName = rank.Name
	}
	var links []entity.SysUserPost
	if err = dao.SysUserPost.Ctx(ctx).Where(dao.SysUserPost.Columns().UserId, row.Id).Scan(&links); err != nil {
		return View{}, err
	}
	postIDs := make([]int64, 0, len(links))
	for _, link := range links {
		postIDs = append(postIDs, link.PostId)
	}
	posts := make([]PostView, 0, len(postIDs))
	if len(postIDs) > 0 {
		var postRows []entity.SysPost
		if err = dao.SysPost.Ctx(ctx).
			WhereIn(dao.SysPost.Columns().Id, postIDs).
			OrderAsc(dao.SysPost.Columns().Sort).
			OrderAsc(dao.SysPost.Columns().Id).
			Scan(&postRows); err != nil {
			return View{}, err
		}
		for _, post := range postRows {
			posts = append(posts, PostView{Id: post.Id, Code: post.Code, Name: post.Name})
		}
	}
	email, phone := row.Email, row.Phone
	idCard, bankCard, address := row.IdCard, row.BankCard, row.Address
	if !unmask {
		email, phone = mask.Email(email), mask.Phone(phone)
		idCard, bankCard, address = mask.IDCard(idCard), mask.BankCard(bankCard), mask.Address(address)
	}
	createdAt := ""
	if row.CreatedAt != nil {
		createdAt = row.CreatedAt.String()
	}
	return View{
		Id:                 row.Id,
		Username:           row.Username,
		Nickname:           row.Nickname,
		Email:              email,
		Phone:              phone,
		IdCard:             idCard,
		BankCard:           bankCard,
		Address:            address,
		Status:             row.Status,
		MustChangePassword: row.MustChangePassword == 1,
		Roles:              roles,
		DeptIDs:            deptIDs,
		RankID:             row.RankId,
		RankName:           rankName,
		PostIDs:            postIDs,
		Posts:              posts,
		CreatedAt:          createdAt,
	}, nil
}

func (s *Service) canUnmask(ctx context.Context) bool {
	allowed, err := authz.Can(ctx, "sensitive:view")
	return err == nil && allowed
}

func (s *Service) recordSensitiveView(ctx context.Context, resource, resourceID string, detail map[string]any) {
	actor, _ := reqctx.UserFrom(ctx)
	if actor == nil || s.audit == nil {
		return
	}
	_ = s.audit.Record(ctx, audit.Event{
		ActorID:       actor.ID,
		ActorUsername: actor.Username,
		Action:        "user.sensitive.view",
		Resource:      resource,
		ResourceID:    resourceID,
		Result:        "success",
		Detail:        detail,
	})
}

func (s *Service) recordChange(ctx context.Context, action string, id int64, detail any) {
	actor, _ := reqctx.UserFrom(ctx)
	if actor == nil || s.audit == nil {
		return
	}
	_ = s.audit.Record(ctx, audit.Event{
		ActorID:       actor.ID,
		ActorUsername: actor.Username,
		Action:        action,
		Resource:      "user",
		ResourceID:    g.NewVar(id).String(),
		Result:        "success",
		Detail:        detail,
	})
}

func (s *Service) ensureRoles(ctx context.Context, roles []string) error {
	if len(roles) == 0 {
		return nil
	}
	count, err := dao.SysRole.Ctx(ctx).WhereIn(dao.SysRole.Columns().Code, roles).Count()
	if err != nil {
		return err
	}
	if count != len(roles) {
		return gerror.NewCode(consts.CodeValidationFailed, "包含不存在的角色")
	}
	return nil
}

func (s *Service) ensureDepts(ctx context.Context, deptIDs []int64) error {
	if len(deptIDs) == 0 {
		return nil
	}
	count, err := dao.SysDept.Ctx(ctx).WhereIn(dao.SysDept.Columns().Id, deptIDs).Count()
	if err != nil {
		return err
	}
	if count != len(deptIDs) {
		return gerror.NewCode(consts.CodeValidationFailed, "包含不存在的部门")
	}
	return nil
}

func (s *Service) ensureDeptScope(ctx context.Context, deptIDs []int64) error {
	if len(deptIDs) == 0 {
		return nil
	}
	superAdmin, err := authz.IsSuperAdmin(ctx)
	if err != nil {
		return err
	}
	if superAdmin {
		return nil
	}
	actor, ok := reqctx.UserFrom(ctx)
	if !ok {
		return gerror.NewCode(consts.CodeTokenInvalid)
	}
	current, err := s.scope.Resolve(ctx, actor.ID)
	if err != nil {
		return err
	}
	if current.Type == scope.TypeAll {
		return nil
	}
	allowed := make(map[int64]struct{}, len(current.DeptIDs))
	for _, id := range current.DeptIDs {
		allowed[id] = struct{}{}
	}
	for _, id := range deptIDs {
		if _, ok := allowed[id]; !ok {
			return gerror.NewCode(consts.CodeForbidden, "不能操作数据范围外的部门")
		}
	}
	return nil
}

func (s *Service) currentPostIDs(ctx context.Context, userID int64) (map[int64]bool, error) {
	var links []entity.SysUserPost
	if err := dao.SysUserPost.Ctx(ctx).Where(dao.SysUserPost.Columns().UserId, userID).Scan(&links); err != nil {
		return nil, err
	}
	current := make(map[int64]bool, len(links))
	for _, link := range links {
		current[link.PostId] = true
	}
	return current, nil
}

// samePostIDs reports whether the requested posts equal the current links, so
// an unchanged assignment writes nothing and records no audit event.
func samePostIDs(current map[int64]bool, next []int64) bool {
	if len(current) != len(next) {
		return false
	}
	for _, id := range next {
		if !current[id] {
			return false
		}
	}
	return true
}

func (s *Service) ensureRankAssignable(ctx context.Context, rankID, currentID int64) error {
	if rankID == 0 {
		return nil
	}
	var rank entity.SysRank
	if err := dao.SysRank.Ctx(ctx).Where(dao.SysRank.Columns().Id, rankID).Scan(&rank); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if rank.Id == 0 {
		return gerror.NewCode(consts.CodeValidationFailed, "职级不存在")
	}
	if rank.Status != 1 && rankID != currentID {
		return gerror.NewCode(consts.CodeValidationFailed, "停用的职级不能分配")
	}
	return nil
}

func (s *Service) ensurePostsAssignable(ctx context.Context, ids []int64, current map[int64]bool) ([]int64, error) {
	ids = uniqueIDs(ids)
	if len(ids) == 0 {
		return []int64{}, nil
	}
	var rows []entity.SysPost
	if err := dao.SysPost.Ctx(ctx).WhereIn(dao.SysPost.Columns().Id, ids).Scan(&rows); err != nil {
		return nil, err
	}
	if len(rows) != len(ids) {
		return nil, gerror.NewCode(consts.CodeValidationFailed, "包含不存在的岗位")
	}
	for _, row := range rows {
		if row.Status != 1 && !current[row.Id] {
			return nil, gerror.NewCode(consts.CodeValidationFailed, "停用的岗位不能分配")
		}
	}
	return ids, nil
}

func uniqueIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func anySet(values ...*string) bool {
	for _, value := range values {
		if value != nil {
			return true
		}
	}
	return false
}

func deref(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
