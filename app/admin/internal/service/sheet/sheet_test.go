package sheet

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/xuri/excelize/v2"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

func buildSheet(t *testing.T, rows [][]any) []byte {
	t.Helper()
	file := excelize.NewFile()
	defer func() {
		_ = file.Close()
	}()
	name := file.GetSheetName(0)
	for i, row := range rows {
		if err := file.SetSheetRow(name, fmt.Sprintf("A%d", i+1), &row); err != nil {
			t.Fatalf("set row %d: %v", i+1, err)
		}
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		t.Fatalf("write buffer: %v", err)
	}
	return buffer.Bytes()
}

func testColumns() []Column {
	return []Column{
		{Field: "name", Label: "名称", Kind: KindText, Required: true, MaxLength: 64},
		{Field: "level", Label: "级别", Kind: KindDict, Dict: []DictItem{{Label: "高", Value: "1"}, {Label: "低", Value: "2"}}},
		{Field: "status", Label: "状态", Kind: KindSwitch},
	}
}

func TestParseMatchesHeadersByLabel(t *testing.T) {
	content := buildSheet(t, [][]any{
		{"状态", "无关列", "名称", "级别"},
		{"启用", "x", "公告", "高"},
	})

	result, err := Parse(context.Background(), content, testColumns())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if result.Failed() {
		t.Fatalf("unexpected errors: %+v", result.Errors())
	}
	if len(result.Rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(result.Rows))
	}
	row := result.Rows[0]
	if row.Number != 2 {
		t.Errorf("row number = %d, want 2", row.Number)
	}
	if got := row.Text("name"); got != "公告" {
		t.Errorf("name = %q, want %q", got, "公告")
	}
	if got := row.Text("level"); got != "1" {
		t.Errorf("level = %q, want %q", got, "1")
	}
	if got := row.Int("status"); got != 1 {
		t.Errorf("status = %d, want 1", got)
	}
}

func TestParseReportsMissingRequiredColumn(t *testing.T) {
	content := buildSheet(t, [][]any{
		{"级别", "状态"},
		{"高", "启用"},
	})

	result, err := Parse(context.Background(), content, testColumns())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !result.Failed() {
		t.Fatal("missing required column should fail the sheet")
	}
	rowError := result.Errors()[0]
	if rowError.Row != 1 || rowError.Column != "名称" {
		t.Fatalf("error = %+v, want row 1 column 名称", rowError)
	}
	if result.Err() == nil {
		t.Fatal("failed result should carry an error")
	}
}

func TestParseReportsCellErrorsPerRow(t *testing.T) {
	content := buildSheet(t, [][]any{
		{"名称", "级别", "状态"},
		{"公告", "中", "未知"},
		{"", "高", "1"},
	})

	result, err := Parse(context.Background(), content, testColumns())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !result.Failed() {
		t.Fatal("invalid cells should fail the sheet")
	}
	if len(result.Rows) != 0 {
		t.Fatalf("rows = %d, want 0", len(result.Rows))
	}
	errors := result.Errors()
	if len(errors) != 3 {
		t.Fatalf("errors = %d, want 3: %+v", len(errors), errors)
	}
	if errors[0].Row != 2 || errors[0].Column != "级别" {
		t.Errorf("error 0 = %+v, want row 2 column 级别", errors[0])
	}
	if errors[1].Row != 2 || errors[1].Column != "状态" {
		t.Errorf("error 1 = %+v, want row 2 column 状态", errors[1])
	}
	if errors[2].Row != 3 || errors[2].Column != "名称" {
		t.Errorf("error 2 = %+v, want row 3 column 名称", errors[2])
	}
}

func TestParseAcceptsSwitchAndDictForms(t *testing.T) {
	content := buildSheet(t, [][]any{
		{"名称", "级别", "状态"},
		{"一", "1", "1"},
		{"二", "低", "禁用"},
	})

	result, err := Parse(context.Background(), content, testColumns())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if result.Failed() {
		t.Fatalf("unexpected errors: %+v", result.Errors())
	}
	if len(result.Rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(result.Rows))
	}
	if got := result.Rows[0].Text("level"); got != "1" {
		t.Errorf("level = %q, want %q", got, "1")
	}
	if got := result.Rows[1].Text("level"); got != "2" {
		t.Errorf("level = %q, want %q", got, "2")
	}
	if got := result.Rows[1].Int("status"); got != 0 {
		t.Errorf("status = %d, want 0", got)
	}
}

func TestParseAcceptsDateForms(t *testing.T) {
	content := buildSheet(t, [][]any{
		{"名称", "时间"},
		{"一", "2024-01-02 15:04:05"},
		{"二", "45292"},
	})
	columns := []Column{
		{Field: "name", Label: "名称", Kind: KindText},
		{Field: "at", Label: "时间", Kind: KindDate},
	}

	result, err := Parse(context.Background(), content, columns)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if result.Failed() {
		t.Fatalf("unexpected errors: %+v", result.Errors())
	}
	if got := result.Rows[0].Time("at").String(); got != "2024-01-02 15:04:05" {
		t.Errorf("time = %q, want %q", got, "2024-01-02 15:04:05")
	}
	if got := result.Rows[1].Time("at").String(); got != "2024-01-01 00:00:00" {
		t.Errorf("serial time = %q, want %q", got, "2024-01-01 00:00:00")
	}
}

func TestParseRejectsTooManyRows(t *testing.T) {
	rows := make([][]any, 0, MaxImportRows+2)
	rows = append(rows, []any{"名称"})
	for i := 0; i < MaxImportRows+1; i++ {
		rows = append(rows, []any{fmt.Sprintf("行 %d", i)})
	}
	content := buildSheet(t, rows)

	_, err := Parse(context.Background(), content, testColumns())
	if err == nil {
		t.Fatal("too many rows should fail")
	}
	if code := gerror.Code(err); code != consts.CodeImportRows {
		t.Fatalf("code = %v, want %v", code, consts.CodeImportRows)
	}
}

func TestParseRejectsTooLargeFile(t *testing.T) {
	content := make([]byte, MaxImportBytes+1)

	_, err := Parse(context.Background(), content, testColumns())
	if err == nil {
		t.Fatal("too large file should fail")
	}
	if code := gerror.Code(err); code != consts.CodeImportRows {
		t.Fatalf("code = %v, want %v", code, consts.CodeImportRows)
	}
}

func TestParseRejectsBrokenFile(t *testing.T) {
	_, err := Parse(context.Background(), []byte("not a spreadsheet"), testColumns())
	if err == nil {
		t.Fatal("broken file should fail")
	}
	if code := gerror.Code(err); code != consts.CodeBadRequest {
		t.Fatalf("code = %v, want %v", code, consts.CodeBadRequest)
	}
}

func TestResultReportsFirstHundredErrors(t *testing.T) {
	result := &Result{}
	for i := 0; i < 150; i++ {
		result.AddError(i+2, "名称", "不能为空")
	}
	if got := len(result.Errors()); got != MaxReportedErrors {
		t.Fatalf("reported errors = %d, want %d", got, MaxReportedErrors)
	}
	if got := result.TotalErrors(); got != 150 {
		t.Fatalf("total errors = %d, want 150", got)
	}
	payload := result.Payload()
	if payload.TotalErrors != 150 || len(payload.Errors) != MaxReportedErrors {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestValidationErrorCarriesPayload(t *testing.T) {
	result := &Result{}
	result.AddError(2, "名称", "不能为空")
	err := result.Err()
	if err == nil {
		t.Fatal("failed result should carry an error")
	}
	carrier, ok := err.(interface{ Data() any })
	if !ok {
		t.Fatal("validation error should carry data")
	}
	payload, ok := carrier.Data().(ErrorPayload)
	if !ok {
		t.Fatalf("data = %T, want ErrorPayload", carrier.Data())
	}
	if payload.TotalErrors != 1 || len(payload.Errors) != 1 {
		t.Fatalf("payload = %+v", payload)
	}
	if code := gerror.Code(err); code != consts.CodeValidationFailed {
		t.Fatalf("code = %v, want %v", code, consts.CodeValidationFailed)
	}
}

func TestTemplateCarriesHeaderOnly(t *testing.T) {
	content, err := Template(testColumns())
	if err != nil {
		t.Fatalf("template: %v", err)
	}
	rows := readSheet(t, content)
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	if strings.Join(rows[0], ",") != "名称,级别,状态" {
		t.Fatalf("header = %v", rows[0])
	}
}

func TestWriteRendersLabelsAndTimes(t *testing.T) {
	columns := []Column{
		{Field: "name", Label: "名称", Kind: KindText},
		{Field: "level", Label: "级别", Kind: KindDict, Dict: []DictItem{{Label: "高", Value: "1"}}},
		{Field: "status", Label: "状态", Kind: KindSwitch},
		{Field: "at", Label: "时间", Kind: KindDate},
	}
	rows := []Row{{
		Number: 2,
		Values: map[string]any{
			"name":   "公告",
			"level":  int64(1),
			"status": int64(1),
			"at":     "2024-01-02 15:04:05",
		},
	}}

	content, err := Write(columns, rows)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	sheet := readSheet(t, content)
	if len(sheet) != 2 {
		t.Fatalf("rows = %d, want 2", len(sheet))
	}
	if got := strings.Join(sheet[1], ","); got != "公告,高,启用,2024-01-02 15:04:05" {
		t.Fatalf("row = %q", got)
	}
}

func TestWriteWithoutRowsStillHasHeader(t *testing.T) {
	content, err := Write(testColumns(), nil)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	sheet := readSheet(t, content)
	if len(sheet) != 1 {
		t.Fatalf("rows = %d, want 1", len(sheet))
	}
}

func readSheet(t *testing.T, content []byte) [][]string {
	t.Helper()
	file, err := excelize.OpenReader(strings.NewReader(string(content)))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() {
		_ = file.Close()
	}()
	rows, err := file.GetRows(file.GetSheetName(0))
	if err != nil {
		t.Fatalf("get rows: %v", err)
	}
	return rows
}
