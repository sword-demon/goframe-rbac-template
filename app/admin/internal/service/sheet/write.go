package sheet

import (
	"fmt"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/xuri/excelize/v2"
)

// Template builds the import template of a module: the header row only.
func Template(columns []Column) ([]byte, error) {
	return Write(columns, nil)
}

// Write builds an xlsx file from the columns and the rows. Dictionary and
// switch columns are rendered as their labels, timestamps as text, and a file
// without rows still carries the header.
func Write(columns []Column, rows []Row) ([]byte, error) {
	file := excelize.NewFile()
	defer func() {
		_ = file.Close()
	}()
	name := file.GetSheetName(0)

	header := make([]any, 0, len(columns))
	for _, column := range columns {
		header = append(header, column.Label)
	}
	if err := file.SetSheetRow(name, "A1", &header); err != nil {
		return nil, err
	}
	if len(columns) > 0 {
		last, err := excelize.ColumnNumberToName(len(columns))
		if err != nil {
			return nil, err
		}
		style, err := file.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true},
			Fill: excelize.Fill{Type: "pattern", Color: []string{"#F2F2F2"}, Pattern: 1},
		})
		if err != nil {
			return nil, err
		}
		if err = file.SetCellStyle(name, "A1", fmt.Sprintf("%s1", last), style); err != nil {
			return nil, err
		}
		if err = file.SetColWidth(name, "A", last, 18); err != nil {
			return nil, err
		}
	}
	for i, row := range rows {
		cells := make([]any, 0, len(columns))
		for _, column := range columns {
			cells = append(cells, exportCell(column, row))
		}
		if err := file.SetSheetRow(name, fmt.Sprintf("A%d", i+2), &cells); err != nil {
			return nil, err
		}
	}
	if err := file.SetPanes(name, &excelize.Panes{
		Freeze:      true,
		Split:       false,
		XSplit:      0,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
		Selection: []excelize.Selection{
			{SQRef: "A2", ActiveCell: "A2", Pane: "bottomLeft"},
		},
	}); err != nil {
		return nil, err
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// exportCell renders one cell of an exported row.
func exportCell(column Column, row Row) any {
	value := row.Value(column.Field)
	if value == nil {
		return ""
	}
	switch column.Kind {
	case KindDict:
		return dictLabel(column, value)
	case KindSwitch:
		if row.Int64(column.Field) == 1 {
			return "启用"
		}
		return "禁用"
	case KindBool:
		if row.Bool(column.Field) {
			return "是"
		}
		return "否"
	case KindDate:
		return formatTime(value)
	case KindInt:
		return row.Int(column.Field)
	case KindInt64:
		return row.Int64(column.Field)
	case KindFloat:
		return row.Float(column.Field)
	default:
		return row.Text(column.Field)
	}
}

// dictLabel renders the label of a dictionary value, and the raw value when
// the option is unknown.
func dictLabel(column Column, value any) string {
	text := fmt.Sprint(value)
	for _, item := range column.Dict {
		if item.Value == text {
			return item.Label
		}
	}
	return text
}

// formatTime renders a timestamp in the sheet time layout.
func formatTime(value any) string {
	switch typed := value.(type) {
	case *gtime.Time:
		if typed == nil {
			return ""
		}
		return typed.Format(TimeLayout)
	case gtime.Time:
		return typed.Format(TimeLayout)
	case time.Time:
		return typed.Format(TimeLayout)
	case string:
		return typed
	default:
		return fmt.Sprint(value)
	}
}
