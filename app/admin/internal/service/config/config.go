package config

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refcache"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

const (
	cacheTTL       = 5 * time.Minute
	publicCacheKey = "\x00public"
)

var valueTypes = map[string]struct{}{
	"string": {},
	"int":    {},
	"bool":   {},
	"json":   {},
}

type View struct {
	Id        int64  `json:"id"`
	Key       string `json:"key"`
	Value     string `json:"value"`
	ValueType string `json:"valueType"`
	Group     string `json:"group"`
	Name      string `json:"name"`
	Remark    string `json:"remark"`
	Builtin   bool   `json:"builtin"`
	Public    bool   `json:"public"`
	CreatedAt string `json:"createdAt"`
}

type PublicValue struct {
	Key       string `json:"key"`
	ValueType string `json:"valueType"`
	Value     any    `json:"value"`
}

type ListQuery struct {
	Keyword  string
	Group    string
	Builtin  *int
	Page     int
	PageSize int
}

type CreateInput struct {
	Key       string
	Value     string
	ValueType string
	Group     string
	Name      string
	Remark    string
	Public    bool
}

type UpdateInput struct {
	Value  string
	Group  string
	Name   string
	Remark string
	Public bool
}

type Param struct {
	Key       string
	ValueType string
	Raw       string
}

type Service struct {
	audit       *audit.Service
	cache       *refcache.Cache[Param]
	publicCache *refcache.Cache[[]PublicValue]
}

func New(auditService *audit.Service) *Service {
	return &Service{
		audit:       auditService,
		cache:       refcache.New[Param](cacheTTL),
		publicCache: refcache.New[[]PublicValue](cacheTTL),
	}
}

func (s *Service) List(ctx context.Context, query ListQuery) (int, []View, error) {
	query.Page, query.PageSize = normalizePage(query.Page, query.PageSize)
	model := dao.SysConfig.Ctx(ctx)
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		model = model.Where("(config_key LIKE ? OR name LIKE ?)", like, like)
	}
	if group := strings.TrimSpace(query.Group); group != "" {
		model = model.Where(dao.SysConfig.Columns().GroupName, group)
	}
	if query.Builtin != nil {
		model = model.Where(dao.SysConfig.Columns().Builtin, *query.Builtin)
	}
	total, err := model.Count()
	if err != nil {
		return 0, nil, err
	}
	var rows []entity.SysConfig
	if err = model.Page(query.Page, query.PageSize).
		OrderAsc(dao.SysConfig.Columns().GroupName).
		OrderAsc(dao.SysConfig.Columns().ConfigKey).
		Scan(&rows); err != nil {
		return 0, nil, err
	}
	views := make([]View, 0, len(rows))
	for _, row := range rows {
		views = append(views, toView(row))
	}
	return total, views, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (int64, error) {
	input.Key = strings.TrimSpace(input.Key)
	input.Name = strings.TrimSpace(input.Name)
	input.ValueType = strings.TrimSpace(input.ValueType)
	if input.Key == "" || input.Name == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "参数键和名称不能为空")
	}
	if input.ValueType == "" {
		input.ValueType = "string"
	}
	if _, ok := valueTypes[input.ValueType]; !ok {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "非法参数类型")
	}
	if err := validateValue(input.ValueType, input.Value); err != nil {
		return 0, err
	}
	count, err := dao.SysConfig.Ctx(ctx).Where(dao.SysConfig.Columns().ConfigKey, input.Key).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(consts.CodeConflict, "参数键已存在")
	}
	group := strings.TrimSpace(input.Group)
	if group == "" {
		group = "default"
	}
	id, err := dao.SysConfig.Ctx(ctx).Data(do.SysConfig{
		ConfigKey:   input.Key,
		ConfigValue: input.Value,
		ValueType:   input.ValueType,
		GroupName:   group,
		Name:        input.Name,
		Remark:      input.Remark,
		Builtin:     0,
		Public:      boolInt(input.Public),
	}).InsertAndGetId()
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "参数键已存在")
		}
		return 0, err
	}
	s.invalidate(input.Key)
	s.record(ctx, "config.create", id, map[string]any{"key": input.Key})
	return id, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) error {
	row, err := s.ensureExists(ctx, id)
	if err != nil {
		return err
	}
	if err = validateValue(row.ValueType, input.Value); err != nil {
		return err
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return gerror.NewCode(consts.CodeValidationFailed, "参数名称不能为空")
	}
	group := strings.TrimSpace(input.Group)
	if group == "" {
		group = "default"
	}
	if _, err = dao.SysConfig.Ctx(ctx).Where(dao.SysConfig.Columns().Id, id).Data(do.SysConfig{
		ConfigValue: input.Value,
		GroupName:   group,
		Name:        input.Name,
		Remark:      input.Remark,
		Public:      boolInt(input.Public),
	}).Update(); err != nil {
		return err
	}
	s.invalidate(row.ConfigKey)
	s.record(ctx, "config.update", id, map[string]any{"key": row.ConfigKey})
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	row, err := s.ensureExists(ctx, id)
	if err != nil {
		return err
	}
	if row.Builtin == 1 {
		return gerror.NewCode(consts.CodeConfigBuiltin)
	}
	if _, err = dao.SysConfig.Ctx(ctx).Where(dao.SysConfig.Columns().Id, id).Delete(); err != nil {
		return err
	}
	s.invalidate(row.ConfigKey)
	s.record(ctx, "config.delete", id, map[string]any{"key": row.ConfigKey})
	return nil
}

func (s *Service) PublicValues(ctx context.Context) ([]PublicValue, error) {
	if cached, ok := s.publicCache.Get(publicCacheKey); ok {
		return cached, nil
	}
	var rows []entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).
		Where(dao.SysConfig.Columns().Public, 1).
		OrderAsc(dao.SysConfig.Columns().ConfigKey).
		Scan(&rows); err != nil {
		return nil, err
	}
	values := make([]PublicValue, 0, len(rows))
	for _, row := range rows {
		value, err := convert(row.ValueType, row.ConfigValue)
		if err != nil {
			return nil, err
		}
		values = append(values, PublicValue{Key: row.ConfigKey, ValueType: row.ValueType, Value: value})
	}
	s.publicCache.Set(publicCacheKey, values)
	return values, nil
}

// invalidate drops the per-key parameter and the public list after a write.
func (s *Service) invalidate(key string) {
	s.cache.Delete(key)
	s.publicCache.Delete(publicCacheKey)
}

// GetInt returns a typed integer parameter, falling back to def when the
// parameter is missing or cannot be interpreted.
func (s *Service) GetInt(ctx context.Context, key string, def int) int {
	param, ok, err := s.lookup(ctx, key)
	if err != nil || !ok || param.ValueType != "int" {
		return def
	}
	value, err := strconv.Atoi(strings.TrimSpace(param.Raw))
	if err != nil {
		return def
	}
	return value
}

func (s *Service) lookup(ctx context.Context, key string) (Param, bool, error) {
	if cached, ok := s.cache.Get(key); ok {
		return cached, true, nil
	}
	var row entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).
		Where(dao.SysConfig.Columns().ConfigKey, key).
		Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Param{}, false, err
	}
	if row.Id == 0 {
		return Param{}, false, nil
	}
	param := Param{Key: row.ConfigKey, ValueType: row.ValueType, Raw: row.ConfigValue}
	s.cache.Set(key, param)
	return param, true, nil
}

func (s *Service) ensureExists(ctx context.Context, id int64) (*entity.SysConfig, error) {
	var row entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).Where(dao.SysConfig.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "系统参数不存在")
	}
	return &row, nil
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
		Resource:      "config",
		ResourceID:    strconv.FormatInt(id, 10),
		Result:        "success",
		Detail:        detail,
	})
}

func validateValue(valueType, value string) error {
	switch valueType {
	case "string":
		if len([]rune(value)) > 1024 {
			return gerror.NewCode(consts.CodeInvalidConfigValue, "字符串参数最多 1024 个字符")
		}
	case "int":
		if _, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64); err != nil {
			return gerror.NewCode(consts.CodeInvalidConfigValue)
		}
	case "bool":
		if value != "true" && value != "false" {
			return gerror.NewCode(consts.CodeInvalidConfigValue)
		}
	case "json":
		if !json.Valid([]byte(value)) {
			return gerror.NewCode(consts.CodeInvalidConfigValue)
		}
	default:
		return gerror.NewCode(consts.CodeValidationFailed, "非法参数类型")
	}
	return nil
}

func convert(valueType, raw string) (any, error) {
	switch valueType {
	case "string":
		return raw, nil
	case "int":
		value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil {
			return nil, gerror.NewCode(consts.CodeInvalidConfigValue)
		}
		return value, nil
	case "bool":
		return raw == "true", nil
	case "json":
		var value any
		if err := json.Unmarshal([]byte(raw), &value); err != nil {
			return nil, gerror.NewCode(consts.CodeInvalidConfigValue)
		}
		return value, nil
	default:
		return nil, gerror.NewCode(consts.CodeValidationFailed, "非法参数类型")
	}
}

func toView(row entity.SysConfig) View {
	createdAt := ""
	if row.CreatedAt != nil {
		createdAt = row.CreatedAt.String()
	}
	return View{
		Id: row.Id, Key: row.ConfigKey, Value: row.ConfigValue, ValueType: row.ValueType,
		Group: row.GroupName, Name: row.Name, Remark: row.Remark,
		Builtin: row.Builtin == 1, Public: row.Public == 1, CreatedAt: createdAt,
	}
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
