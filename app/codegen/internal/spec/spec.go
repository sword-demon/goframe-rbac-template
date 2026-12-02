// Package spec owns the committed module spec: its schema, inference from an
// existing table, validation, and the naming rules shared by every template.
package spec

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Spec is the committed, reviewable description of a generated module. The
// table provides physical structure; the spec provides interface semantics.
type Spec struct {
	Version     int      `yaml:"version"`
	Module      string   `yaml:"module"`
	Table       string   `yaml:"table"`
	Route       string   `yaml:"route"`
	Menu        Menu     `yaml:"menu"`
	Permissions []string `yaml:"permissions"`
	DataScope   string   `yaml:"dataScope,omitempty"`
	Audit       bool     `yaml:"audit,omitempty"`
	Fields      []Field  `yaml:"fields"`
	// v1.5 keys. They are legal only in version: 2 specs.
	Details    []Detail `yaml:"details,omitempty"`
	Tree       *Tree    `yaml:"tree,omitempty"`
	BatchField string   `yaml:"batchField,omitempty"`
	Import     bool     `yaml:"import,omitempty"`
	Export     bool     `yaml:"export,omitempty"`
}

// Detail is one child table of an aggregate module. It has no route, menu or
// permission codes of its own; the master module owns the whole slice.
type Detail struct {
	Table      string  `yaml:"table"`
	ForeignKey string  `yaml:"foreignKey"`
	Fields     []Field `yaml:"fields"`
}

// Tree marks the module as an adjacency-list tree rooted at parentColumn.
type Tree struct {
	ParentColumn string `yaml:"parentColumn"`
}

// HasNewKeys reports whether the spec uses a v2-only key.
func (s Spec) HasNewKeys() bool {
	return len(s.Details) > 0 || s.Tree != nil || s.BatchField != "" || s.Import || s.Export
}

// HasDetailTable reports whether the module claims the table as a child.
func (s Spec) HasDetailTable(table string) bool {
	for _, detail := range s.Details {
		if detail.Table == table {
			return true
		}
	}
	return false
}

// Menu describes the generated menu node.
type Menu struct {
	Name   string `yaml:"name"`
	Parent string `yaml:"parent"`
	Icon   string `yaml:"icon"`
	Sort   int    `yaml:"sort,omitempty"`
}

// Field is one column's interface semantics. Physical nullability, length and
// type come from the table; this file records what the screen should do.
type Field struct {
	Column    string `yaml:"column"`
	Label     string `yaml:"label"`
	Control   string `yaml:"control"`
	Required  bool   `yaml:"required,omitempty"`
	MaxLength int    `yaml:"maxLength,omitempty"`
	List      bool   `yaml:"list"`
	Form      bool   `yaml:"form"`
	Query     string `yaml:"query,omitempty"`
	Dict      string `yaml:"dict,omitempty"`
	Mask      string `yaml:"mask,omitempty"`
}

// Field returns the spec field for a column.
func (s Spec) Field(column string) (Field, bool) {
	for _, field := range s.Fields {
		if field.Column == column {
			return field, true
		}
	}
	return Field{}, false
}

// Path is the committed spec location for a module.
func Path(root, module string) string {
	return filepath.Join(root, "app", "admin", "manifest", "codegen", module+".yaml")
}

// Dir is the committed spec directory.
func Dir(root string) string {
	return filepath.Join(root, "app", "admin", "manifest", "codegen")
}

// LoadAll reads every committed spec, so a module can detect that a child
// table already belongs to another aggregate.
func LoadAll(root string) ([]Spec, error) {
	entries, err := os.ReadDir(Dir(root))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	specs := make([]Spec, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".yaml" {
			continue
		}
		loaded, loadErr := Load(filepath.Join(Dir(root), entry.Name()))
		if loadErr != nil {
			return nil, loadErr
		}
		specs = append(specs, loaded)
	}
	return specs, nil
}

// Load reads and parses a spec file.
func Load(path string) (Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Spec{}, err
	}
	var out Spec
	if err = yaml.Unmarshal(data, &out); err != nil {
		return Spec{}, err
	}
	return out, nil
}

// Marshal renders a spec in the committed form.
func Marshal(s Spec) ([]byte, error) {
	return yaml.Marshal(s)
}

// Save writes a spec, creating the manifest directory when needed.
func Save(path string, s Spec) error {
	data, err := Marshal(s)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
