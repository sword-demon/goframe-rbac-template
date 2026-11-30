package dict

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refcache"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

const cacheTTL = 5 * time.Minute

type TypeView struct {
	Id        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Status    int    `json:"status"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
}

type ItemView struct {
	Id        int64  `json:"id"`
	TypeId    int64  `json:"typeId"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	Sort      int    `json:"sort"`
	TagColor  string `json:"tagColor"`
	IsDefault bool   `json:"isDefault"`
	Status    int    `json:"status"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
}

type Lookup struct {
	Type  TypeView   `json:"type"`
	Items []ItemView `json:"items"`
}

type ListQuery struct {
	Keyword  string
	Status   *int
	Page     int
	PageSize int
}

type CreateTypeInput struct {
	Code   string
	Name   string
	Status int
	Remark string
}

type UpdateTypeInput struct {
	Name   string
	Status int
	Remark string
}

type CreateItemInput struct {
	Label     string
	Value     string
	Sort      int
	TagColor  string
	IsDefault bool
	Status    int
	Remark    string
}

type UpdateItemInput struct {
	Label     string
	Sort      int
	TagColor  string
	IsDefault bool
	Status    int
	Remark    string
}

type Service struct {
	audit *audit.Service
	cache *refcache.Cache[Lookup]
}

func New(auditService *audit.Service) *Service {
	return &Service{audit: auditService, cache: refcache.New[Lookup](cacheTTL)}
}

func (s *Service) ListTypes(ctx context.Context, query ListQuery) (int, []TypeView, error) {
	query.Page, query.PageSize = normalizePage(query.Page, query.PageSize)
	model := dao.SysDictType.Ctx(ctx)
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		model = model.Where("(code LIKE ? OR name LIKE ?)", like, like)
	}
	if query.Status != nil {
		model = model.Where(dao.SysDictType.Columns().Status, *query.Status)
	}
	total, err := model.Count()
	if err != nil {
		return 0, nil, err
	}
	var rows []entity.SysDictType
	if err = model.Page(query.Page, query.PageSize).
		OrderAsc(dao.SysDictType.Columns().Id).
		Scan(&rows); err != nil {
		return 0, nil, err
	}
	views := make([]TypeView, 0, len(rows))
	for _, row := range rows {
		views = append(views, toTypeView(row))
	}
	return total, views, nil
}

func (s *Service) CreateType(ctx context.Context, input CreateTypeInput) (int64, error) {
	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	if input.Code == "" || input.Name == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "字典编码和名称不能为空")
	}
	if err := validateStatus(input.Status); err != nil {
		return 0, err
	}
	count, err := dao.SysDictType.Ctx(ctx).Where(dao.SysDictType.Columns().Code, input.Code).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(consts.CodeConflict, "字典编码已存在")
	}
	id, err := dao.SysDictType.Ctx(ctx).Data(do.SysDictType{
		Code:   input.Code,
		Name:   input.Name,
		Status: input.Status,
		Remark: input.Remark,
	}).InsertAndGetId()
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "字典编码已存在")
		}
		return 0, err
	}
	s.record(ctx, "dict.type.create", id, map[string]any{"code": input.Code})
	return id, nil
}

func (s *Service) UpdateType(ctx context.Context, id int64, input UpdateTypeInput) error {
	row, err := s.ensureType(ctx, id)
	if err != nil {
		return err
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return gerror.NewCode(consts.CodeValidationFailed, "字典名称不能为空")
	}
	if err = validateStatus(input.Status); err != nil {
		return err
	}
	if _, err = dao.SysDictType.Ctx(ctx).Where(dao.SysDictType.Columns().Id, id).Data(do.SysDictType{
		Name:   input.Name,
		Status: input.Status,
		Remark: input.Remark,
	}).Update(); err != nil {
		return err
	}
	s.cache.Delete(row.Code)
	s.record(ctx, "dict.type.update", id, map[string]any{"code": row.Code})
	return nil
}

func (s *Service) DeleteType(ctx context.Context, id int64) error {
	row, err := s.ensureType(ctx, id)
	if err != nil {
		return err
	}
	items, err := dao.SysDictItem.Ctx(ctx).Where(dao.SysDictItem.Columns().TypeId, id).Count()
	if err != nil {
		return err
	}
	if items > 0 {
		return gerror.NewCode(consts.CodeDictTypeInUse)
	}
	if _, err = dao.SysDictType.Ctx(ctx).Where(dao.SysDictType.Columns().Id, id).Delete(); err != nil {
		return err
	}
	s.cache.Delete(row.Code)
	s.record(ctx, "dict.type.delete", id, map[string]any{"code": row.Code})
	return nil
}

func (s *Service) ListItems(ctx context.Context, typeID int64) ([]ItemView, error) {
	if _, err := s.ensureType(ctx, typeID); err != nil {
		return nil, err
	}
	var rows []entity.SysDictItem
	if err := dao.SysDictItem.Ctx(ctx).
		Where(dao.SysDictItem.Columns().TypeId, typeID).
		OrderAsc(dao.SysDictItem.Columns().Sort).
		OrderAsc(dao.SysDictItem.Columns().Id).
		Scan(&rows); err != nil {
		return nil, err
	}
	views := make([]ItemView, 0, len(rows))
	for _, row := range rows {
		views = append(views, toItemView(row))
	}
	return views, nil
}

func (s *Service) CreateItem(ctx context.Context, typeID int64, input CreateItemInput) (int64, error) {
	dictType, err := s.ensureType(ctx, typeID)
	if err != nil {
		return 0, err
	}
	input.Label = strings.TrimSpace(input.Label)
	input.Value = strings.TrimSpace(input.Value)
	if input.Label == "" || input.Value == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "字典标签和值不能为空")
	}
	if err = validateStatus(input.Status); err != nil {
		return 0, err
	}
	count, err := dao.SysDictItem.Ctx(ctx).
		Where(dao.SysDictItem.Columns().TypeId, typeID).
		Where(dao.SysDictItem.Columns().Value, input.Value).
		Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(consts.CodeConflict, "字典值已存在")
	}
	var id int64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if input.IsDefault {
			if _, err := tx.Model(dao.SysDictItem.Table()).
				Where(dao.SysDictItem.Columns().TypeId, typeID).
				Where(dao.SysDictItem.Columns().IsDefault, 1).
				Data(do.SysDictItem{IsDefault: 0}).
				Update(); err != nil {
				return err
			}
		}
		id, err = tx.Model(dao.SysDictItem.Table()).Data(do.SysDictItem{
			TypeId:    typeID,
			Label:     input.Label,
			Value:     input.Value,
			Sort:      input.Sort,
			TagColor:  input.TagColor,
			IsDefault: boolInt(input.IsDefault),
			Status:    input.Status,
			Remark:    input.Remark,
		}).InsertAndGetId()
		return err
	})
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "字典值已存在")
		}
		return 0, err
	}
	s.cache.Delete(dictType.Code)
	s.record(ctx, "dict.item.create", id, map[string]any{"typeCode": dictType.Code, "value": input.Value})
	return id, nil
}

func (s *Service) UpdateItem(ctx context.Context, id int64, input UpdateItemInput) error {
	item, err := s.ensureItem(ctx, id)
	if err != nil {
		return err
	}
	dictType, err := s.ensureType(ctx, item.TypeId)
	if err != nil {
		return err
	}
	input.Label = strings.TrimSpace(input.Label)
	if input.Label == "" {
		return gerror.NewCode(consts.CodeValidationFailed, "字典标签不能为空")
	}
	if err = validateStatus(input.Status); err != nil {
		return err
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if input.IsDefault {
			if _, err := tx.Model(dao.SysDictItem.Table()).
				Where(dao.SysDictItem.Columns().TypeId, item.TypeId).
				Where(dao.SysDictItem.Columns().IsDefault, 1).
				WhereNot(dao.SysDictItem.Columns().Id, id).
				Data(do.SysDictItem{IsDefault: 0}).
				Update(); err != nil {
				return err
			}
		}
		_, err := tx.Model(dao.SysDictItem.Table()).
			Where(dao.SysDictItem.Columns().Id, id).
			Data(do.SysDictItem{
				Label:     input.Label,
				Sort:      input.Sort,
				TagColor:  input.TagColor,
				IsDefault: boolInt(input.IsDefault),
				Status:    input.Status,
				Remark:    input.Remark,
			}).Update()
		return err
	})
	if err != nil {
		return err
	}
	s.cache.Delete(dictType.Code)
	s.record(ctx, "dict.item.update", id, map[string]any{"typeCode": dictType.Code})
	return nil
}

func (s *Service) DeleteItem(ctx context.Context, id int64) error {
	item, err := s.ensureItem(ctx, id)
	if err != nil {
		return err
	}
	dictType, err := s.ensureType(ctx, item.TypeId)
	if err != nil {
		return err
	}
	if _, err = dao.SysDictItem.Ctx(ctx).Where(dao.SysDictItem.Columns().Id, id).Delete(); err != nil {
		return err
	}
	s.cache.Delete(dictType.Code)
	s.record(ctx, "dict.item.delete", id, map[string]any{"typeCode": dictType.Code})
	return nil
}

func (s *Service) Lookup(ctx context.Context, code string) (*Lookup, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, gerror.NewCode(consts.CodeNotFound, "字典类型不存在")
	}
	if cached, ok := s.cache.Get(code); ok {
		return &cached, nil
	}
	var dictType entity.SysDictType
	if err := dao.SysDictType.Ctx(ctx).
		Where(dao.SysDictType.Columns().Code, code).
		Where(dao.SysDictType.Columns().Status, 1).
		Scan(&dictType); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if dictType.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "字典类型不存在")
	}
	var rows []entity.SysDictItem
	if err := dao.SysDictItem.Ctx(ctx).
		Where(dao.SysDictItem.Columns().TypeId, dictType.Id).
		Where(dao.SysDictItem.Columns().Status, 1).
		OrderAsc(dao.SysDictItem.Columns().Sort).
		OrderAsc(dao.SysDictItem.Columns().Id).
		Scan(&rows); err != nil {
		return nil, err
	}
	lookup := Lookup{Type: toTypeView(dictType), Items: make([]ItemView, 0, len(rows))}
	for _, row := range rows {
		lookup.Items = append(lookup.Items, toItemView(row))
	}
	s.cache.Set(code, lookup)
	return &lookup, nil
}

func (s *Service) ensureType(ctx context.Context, id int64) (*entity.SysDictType, error) {
	var row entity.SysDictType
	if err := dao.SysDictType.Ctx(ctx).Where(dao.SysDictType.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "字典类型不存在")
	}
	return &row, nil
}

func (s *Service) ensureItem(ctx context.Context, id int64) (*entity.SysDictItem, error) {
	var row entity.SysDictItem
	if err := dao.SysDictItem.Ctx(ctx).Where(dao.SysDictItem.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "字典项不存在")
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
		Resource:      "dict",
		ResourceID:    strconv.FormatInt(id, 10),
		Result:        "success",
		Detail:        detail,
	})
}

func toTypeView(row entity.SysDictType) TypeView {
	createdAt := ""
	if row.CreatedAt != nil {
		createdAt = row.CreatedAt.String()
	}
	return TypeView{
		Id: row.Id, Code: row.Code, Name: row.Name, Status: row.Status, Remark: row.Remark, CreatedAt: createdAt,
	}
}

func toItemView(row entity.SysDictItem) ItemView {
	createdAt := ""
	if row.CreatedAt != nil {
		createdAt = row.CreatedAt.String()
	}
	return ItemView{
		Id: row.Id, TypeId: row.TypeId, Label: row.Label, Value: row.Value, Sort: row.Sort,
		TagColor: row.TagColor, IsDefault: row.IsDefault == 1, Status: row.Status,
		Remark: row.Remark, CreatedAt: createdAt,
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

func validateStatus(status int) error {
	if status != 0 && status != 1 {
		return gerror.NewCode(consts.CodeValidationFailed, "非法状态")
	}
	return nil
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
