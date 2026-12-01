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
