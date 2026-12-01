// Package project locates the repository, its module path, and the database
// link the generator should introspect.
package project

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// FindRoot walks up from start until it finds the go.mod that defines the
// repository root.
func FindRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("未找到 go.mod（从 %s 向上查找）", start)
		}
		dir = parent
	}
}

// ImportPrefix reads the module path from go.mod for generated Go imports.
func ImportPrefix(root string) (string, error) {
	file, err := os.Open(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if after, ok := strings.CutPrefix(line, "module "); ok {
			return strings.TrimSpace(after), nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("%s/go.mod 缺少 module 行", root)
}

type configFile struct {
	Database struct {
		Default struct {
			Link string `yaml:"link"`
		} `yaml:"default"`
	} `yaml:"database"`
}

// DSN resolves the database link in this order: explicit flag, DATABASE_DSN,
// then the gitignored local config, then the committed default. It deliberately
// ignores app/admin/hack/config.yaml, which is the gf CLI's development link
// and may point at a different database.
func DSN(root, flag string) (string, error) {
	if link := strings.TrimSpace(flag); link != "" {
		return link, nil
	}
	if link := strings.TrimSpace(os.Getenv("DATABASE_DSN")); link != "" {
		return link, nil
	}
	for _, name := range []string{"config.yaml", "config.default.yaml"} {
		path := filepath.Join(root, "app", "admin", "manifest", "config", name)
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", err
		}
		var config configFile
		if err = yaml.Unmarshal(data, &config); err != nil {
			return "", fmt.Errorf("解析 %s: %w", path, err)
		}
		if link := strings.TrimSpace(config.Database.Default.Link); link != "" {
			return link, nil
		}
	}
	return "", fmt.Errorf("未找到数据库 DSN：设置 DATABASE_DSN、传 --dsn，或配置 app/admin/manifest/config/config.yaml")
}
