package sheet

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/xuri/excelize/v2"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

// timeLayouts are the accepted text forms of a timestamp, most specific
// first. An Excel date cell is rendered with its own number format, so the
// short forms are accepted too.
var timeLayouts = []string{
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"2006-01-02",
	"2006/01/02 15:04:05",
	"2006/01/02",
	"01/02/2006 15:04:05",
	"01/02/2006",
	"01/02/06",
}

// Parse reads an xlsx sheet and maps its rows onto the given columns. The
// header row is matched by label, so the order of the columns does not
// matter; unknown columns are ignored, and a missing required column fails
// the sheet. Cell problems are collected per row and reported together.
func Parse(ctx context.Context, content []byte, columns []Column) (*Result, error) {
	if len(content) == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "导入文件为空")
	}
	if len(content) > MaxImportBytes {
		return nil, limitError(fmt.Sprintf("导入文件不能超过 %d MB", MaxImportBytes>>20))
	}
	file, err := excelize.OpenReader(bytes.NewReader(content))
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "导入文件无法解析，请使用 xlsx 格式")
	}
	defer func() {
		_ = file.Close()
	}()

	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "导入文件没有工作表")
	}
	rows, err := file.GetRows(sheets[0])
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "导入文件无法解析，请使用 xlsx 格式")
	}
	if len(rows) == 0 {
		return nil, gerror.NewCode(consts.CodeValidationFailed, "导入文件没有表头")
	}

	dataRows := 0
	for _, row := range rows[1:] {
		if !isEmptyRow(row) {
			dataRows++
		}
	}
	if dataRows > MaxImportRows {
		return nil, limitError(fmt.Sprintf("导入数据不能超过 %d 行", MaxImportRows))
	}

	result := &Result{}
	matched, ok := matchColumns(result, rows[0], columns)
	if !ok {
		return result, nil
	}
	for rowIndex := 1; rowIndex < len(rows); rowIndex++ {
		raw := rows[rowIndex]
		if isEmptyRow(raw) {
			continue
		}
		number := rowIndex + 1
		row := Row{Number: number, Values: make(map[string]any, len(matched))}
		failed := false
		for _, column := range matched {
			cell := ""
			if column.index < len(raw) {
				cell = raw[column.index]
			}
			value, err := convert(ctx, column.Column, cell)
			if err != nil {
				result.AddError(number, column.Label, err.Error())
				failed = true
				continue
			}
			if value == nil {
				if column.Required {
					result.AddError(number, column.Label, "不能为空")
					failed = true
				}
				continue
			}
			row.Values[column.Field] = value
		}
		if !failed {
			result.Rows = append(result.Rows, row)
		}
	}
	return result, nil
}

// matchedColumn is a column with the header index it was matched to.
type matchedColumn struct {
	Column
	index int
}

// matchColumns pairs the header row with the columns by label. It reports
// false when a required column is missing, and the result then carries the
// error.
func matchColumns(result *Result, header []string, columns []Column) ([]matchedColumn, bool) {
	index := make(map[string]int, len(header))
	for i, cell := range header {
		label := strings.TrimSpace(cell)
		if label == "" {
			continue
		}
		if _, exists := index[label]; exists {
			continue
		}
		index[label] = i
	}

	matched := make([]matchedColumn, 0, len(columns))
	complete := true
	for _, column := range columns {
		position, ok := index[column.Label]
		if !ok {
			if column.Required {
				result.AddError(1, column.Label, "缺少必需列")
				complete = false
			}
			continue
		}
		matched = append(matched, matchedColumn{Column: column, index: position})
	}
	return matched, complete
}

// convert reads one cell. An empty cell has no value, so it is reported as a
// nil value instead of an error.
func convert(ctx context.Context, column Column, cell string) (any, error) {
	raw := strings.TrimSpace(cell)
	if raw == "" {
		return nil, nil
	}
	switch column.Kind {
	case KindText:
		if column.MaxLength > 0 && len([]rune(raw)) > column.MaxLength {
			return nil, gerror.Newf("长度不能超过 %d 个字符", column.MaxLength)
		}
		return raw, nil
	case KindInt:
		number, err := strconv.Atoi(raw)
		if err != nil {
			return nil, gerror.New("不是合法的整数")
		}
		return number, nil
	case KindInt64:
		number, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, gerror.New("不是合法的整数")
		}
		return number, nil
	case KindFloat:
		number, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, gerror.New("不是合法的数字")
		}
		return number, nil
	case KindSwitch:
		switch raw {
		case "1", "启用", "是":
			return 1, nil
		case "0", "禁用", "否":
			return 0, nil
		default:
			return nil, gerror.New("只接受 1/0 或 启用/禁用")
		}
	case KindBool:
		switch raw {
		case "1", "true", "是":
			return true, nil
		case "0", "false", "否":
			return false, nil
		default:
			return nil, gerror.New("只接受 1/0 或 是/否")
		}
	case KindDate:
		return parseTime(raw)
	case KindDict:
		return convertDict(column, raw)
	case KindDept:
		if column.Resolve != nil {
			return column.Resolve(ctx, raw)
		}
		number, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, gerror.New("不是合法的部门 ID")
		}
		return number, nil
	default:
		return raw, nil
	}
}

// convertDict accepts the label or the value of a dictionary option.
func convertDict(column Column, raw string) (any, error) {
	for _, item := range column.Dict {
		if item.Label != raw && item.Value != raw {
			continue
		}
		if !column.Numeric {
			return item.Value, nil
		}
		number, err := strconv.ParseInt(item.Value, 10, 64)
		if err != nil {
			return nil, gerror.Newf("字典值 %q 不是数字", item.Value)
		}
		return number, nil
	}
	return nil, gerror.Newf("不是有效的字典值: %s", raw)
}

// parseTime accepts the text forms of a timestamp and the serial number of an
// Excel date cell.
func parseTime(raw string) (*gtime.Time, error) {
	for _, layout := range timeLayouts {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return gtime.NewFromTime(parsed), nil
		}
	}
	if serial, err := strconv.ParseFloat(raw, 64); err == nil {
		if parsed, err := excelize.ExcelDateToTime(serial, false); err == nil {
			return gtime.NewFromTime(parsed), nil
		}
	}
	return nil, gerror.Newf("不是合法的日期: %s", raw)
}

// isEmptyRow reports whether a row carries no value at all.
func isEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}
