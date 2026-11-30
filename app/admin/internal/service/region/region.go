package region

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
)

const rootParentCode = "000000"

type View struct {
	Code       string `json:"code"`
	ParentCode string `json:"parentCode"`
	Name       string `json:"name"`
	Level      int    `json:"level"`
	Sort       int    `json:"sort"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) Children(ctx context.Context, parentCode string) ([]View, error) {
	parentCode = strings.TrimSpace(parentCode)
	if parentCode == "" {
		parentCode = rootParentCode
	}
	if len(parentCode) != 6 {
		return []View{}, nil
	}
	var rows []entity.SysRegion
	if err := dao.SysRegion.Ctx(ctx).
		Where(dao.SysRegion.Columns().ParentCode, parentCode).
		OrderAsc(dao.SysRegion.Columns().Sort).
		OrderAsc(dao.SysRegion.Columns().Code).
		Scan(&rows); err != nil {
		return nil, err
	}
	views := make([]View, 0, len(rows))
	for _, row := range rows {
		views = append(views, toView(row))
	}
	return views, nil
}

func (s *Service) Get(ctx context.Context, code string) (*View, error) {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return nil, gerror.NewCode(consts.CodeNotFound, "行政区划不存在")
	}
	var row entity.SysRegion
	if err := dao.SysRegion.Ctx(ctx).Where(dao.SysRegion.Columns().Code, code).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Code == "" {
		return nil, gerror.NewCode(consts.CodeNotFound, "行政区划不存在")
	}
	view := toView(row)
	return &view, nil
}

func toView(row entity.SysRegion) View {
	return View{
		Code: row.Code, ParentCode: row.ParentCode, Name: row.Name, Level: row.Level, Sort: row.Sort,
	}
}
