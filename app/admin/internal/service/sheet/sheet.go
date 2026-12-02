// Package sheet will own xlsx import and export: header matching by label,
// value conversion from dictionaries and controls, all-or-nothing validation,
// and file generation. The limits below are enforced by generated endpoints.
//
// Ticket 04 fills in the implementation; this skeleton fixes the package and
// the caps the API promises.
package sheet

const (
	// MaxImportRows is the most data rows one upload may carry.
	MaxImportRows = 5000
	// MaxImportBytes is the largest upload accepted.
	MaxImportBytes = 10 << 20
	// MaxExportRows is the most rows one export may produce.
	MaxExportRows = 10000
)
