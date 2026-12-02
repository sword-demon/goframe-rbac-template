// Package sheet owns the runtime semantics of spreadsheet import and export:
// header matching by label, cell conversion for the column kinds a module
// declares, the row and byte limits, and the xlsx writer. Generated code only
// maps its own fields onto these helpers.
package sheet

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

const (
	// MaxImportRows is the most data rows one upload may carry.
	MaxImportRows = 5000
	// MaxImportBytes is the largest upload accepted.
	MaxImportBytes = 10 << 20
	// MaxExportRows is the most rows one export may produce.
	MaxExportRows = 10000
	// MaxReportedErrors is the most row errors one response reports.
	MaxReportedErrors = 100
	// TimeLayout is the text form of a timestamp in a sheet.
	TimeLayout = "2006-01-02 15:04:05"
	// DateLayout is the text form of a date in a sheet.
	DateLayout = "2006-01-02"
)

// Kind is the cell type of one sheet column. It decides how a cell is read on
// import and how it is rendered on export.
type Kind string

const (
	// KindText is a plain string column.
	KindText Kind = "text"
	// KindInt is an integer column.
	KindInt Kind = "int"
	// KindInt64 is a 64 bit integer column, such as a department id.
	KindInt64 Kind = "int64"
	// KindFloat is a decimal column.
	KindFloat Kind = "float"
	// KindSwitch is the 0/1 status column.
	KindSwitch Kind = "switch"
	// KindBool is a boolean column.
	KindBool Kind = "bool"
	// KindDate is a timestamp column.
	KindDate Kind = "date"
	// KindDict is a dictionary column.
	KindDict Kind = "dict"
	// KindDept is a department column.
	KindDept Kind = "dept"
)

// DictItem is one accepted option of a dictionary column. Import accepts the
// label or the value, export writes the label.
type DictItem struct {
	Label string
	Value string
}

// Column describes one sheet column. Label is the header text, matched
// exactly on import; Field is the key the parsed values are stored under.
type Column struct {
	Field     string
	Label     string
	Kind      Kind
	Required  bool
	MaxLength int
	// Dict lists the accepted options of a KindDict column.
	Dict []DictItem
	// Numeric marks a dictionary column whose value is numeric.
	Numeric bool
	// Resolve converts a cell the package cannot interpret alone, such as a
	// department given by id or by unique name. It returns the value to store.
	Resolve func(ctx context.Context, raw string) (any, error)
}

// Row is one parsed data row. Number is the row number in the sheet, so the
// header row is 1.
type Row struct {
	Number int
	Values map[string]any
}

// Text returns the string value of a column.
func (r Row) Text(field string) string {
	value, ok := r.Values[field]
	if !ok {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

// Int returns the integer value of a column, or 0 when it is absent.
func (r Row) Int(field string) int {
	return int(r.Int64(field))
}

// Int64 returns the 64 bit integer value of a column, or 0 when it is absent.
func (r Row) Int64(field string) int64 {
	switch value := r.Values[field].(type) {
	case int64:
		return value
	case int:
		return int64(value)
	case float64:
		return int64(value)
	case string:
		number, _ := strconv.ParseInt(value, 10, 64)
		return number
	default:
		return 0
	}
}

// Float returns the decimal value of a column, or 0 when it is absent.
func (r Row) Float(field string) float64 {
	switch value := r.Values[field].(type) {
	case float64:
		return value
	case int64:
		return float64(value)
	case int:
		return float64(value)
	case string:
		number, _ := strconv.ParseFloat(value, 64)
		return number
	default:
		return 0
	}
}

// Bool returns the boolean value of a column, or false when it is absent.
func (r Row) Bool(field string) bool {
	switch value := r.Values[field].(type) {
	case bool:
		return value
	case int64:
		return value != 0
	case int:
		return value != 0
	case float64:
		return value != 0
	default:
		return false
	}
}

// Time returns the timestamp value of a column, or nil when it is absent.
func (r Row) Time(field string) *gtime.Time {
	switch value := r.Values[field].(type) {
	case *gtime.Time:
		return value
	case gtime.Time:
		return &value
	default:
		return nil
	}
}

// Value returns the raw value of a column.
func (r Row) Value(field string) any {
	return r.Values[field]
}

// Has reports whether a column carried a value.
func (r Row) Has(field string) bool {
	_, ok := r.Values[field]
	return ok
}

// RowError is one problem found in one cell.
type RowError struct {
	Row     int    `json:"row"`
	Column  string `json:"column"`
	Message string `json:"message"`
}

// ErrorPayload is the body of a failed import: the first hundred row errors
// and the total number of problems.
type ErrorPayload struct {
	Errors      []RowError `json:"errors"`
	TotalErrors int        `json:"totalErrors"`
}

// ValidationError is returned when a sheet does not pass validation. It
// carries the row errors so the response can report them next to the code.
type ValidationError struct {
	message string
	payload ErrorPayload
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return e.message
}

// Code reports the business code of a failed validation.
func (e *ValidationError) Code() gcode.Code {
	return consts.CodeValidationFailed
}

// Data returns the row errors of a failed validation.
func (e *ValidationError) Data() any {
	return e.payload
}

// Result holds the parsed rows and the problems found while parsing them.
type Result struct {
	// Rows holds the rows that passed every cell check.
	Rows []Row
	// errors holds every problem, including the ones beyond the reported
	// hundred.
	errors []RowError
}

// AddError records one problem.
func (r *Result) AddError(row int, column, message string) {
	r.errors = append(r.errors, RowError{Row: row, Column: column, Message: message})
}

// Failed reports whether any problem was found.
func (r *Result) Failed() bool {
	return len(r.errors) > 0
}

// TotalErrors is the number of problems found.
func (r *Result) TotalErrors() int {
	return len(r.errors)
}

// Errors returns the first hundred problems.
func (r *Result) Errors() []RowError {
	if len(r.errors) <= MaxReportedErrors {
		return r.errors
	}
	return r.errors[:MaxReportedErrors]
}

// Payload is the reported form of the problems.
func (r *Result) Payload() ErrorPayload {
	return ErrorPayload{Errors: r.Errors(), TotalErrors: len(r.errors)}
}

// Err returns the validation error of a failed result, or nil.
func (r *Result) Err() error {
	if !r.Failed() {
		return nil
	}
	message := fmt.Sprintf("导入校验失败，共 %d 处问题", len(r.errors))
	return &ValidationError{message: message, payload: r.Payload()}
}

// Failed builds the validation error of one failed row, so a row that breaks a
// database rule is reported the same way as a row that breaks a cell rule.
func Failed(row int, column, message string) error {
	return &ValidationError{
		message: message,
		payload: ErrorPayload{
			Errors:      []RowError{{Row: row, Column: column, Message: message}},
			TotalErrors: 1,
		},
	}
}

// limitError reports a sheet that is too large to accept.
func limitError(message string) error {
	return gerror.NewCode(consts.CodeImportRows, message)
}
