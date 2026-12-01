package spec

import (
	"strings"
	"unicode"
)

// ModuleFromTable drops the template's table prefix. The spec keeps the rest
// verbatim as the module code, permission prefix and file stem.
func ModuleFromTable(table string) string {
	return strings.TrimPrefix(table, "sys_")
}

// GoPackage is the import path segment and package name for the generated
// service: underscores are not allowed in a Go package identifier.
func GoPackage(module string) string {
	return strings.ReplaceAll(module, "_", "")
}

// GoName is the exported Go identifier prefix for the module's types.
func GoName(module string) string {
	return camel(module)
}

// Kebab is the module code in URL and view-path form.
func Kebab(module string) string {
	return strings.ReplaceAll(module, "_", "-")
}

// Route is the naive plural API route the spec may override.
func Route(module string) string {
	return "/" + Kebab(module) + "s"
}

// MenuPath is the frontend menu path. It follows the same convention the
// generated view uses, so an unauthorized deep link can be recognised.
func MenuPath(module string) string {
	return "/system/" + Kebab(module)
}

// MenuCode is the permission code of the generated menu node.
func MenuCode(module string) string {
	return "menu:system:" + module
}

// Component is the dynamic-route component key and view path under views/.
func Component(module string) string {
	return "system/" + Kebab(module) + "/index"
}

// JSONName converts a snake_case column to the camelCase JSON name used by the
// API, the TypeScript client and the view.
func JSONName(column string) string {
	return lowerFirst(camel(column))
}

// ClientName is the exported API client object in web/src/api/generated.
func ClientName(module string) string {
	return lowerFirst(camel(module)) + "Api"
}

// PermissionCodes are the four fixed action codes every generated module uses.
func PermissionCodes(module string) []string {
	return []string{
		module + ":list",
		module + ":create",
		module + ":update",
		module + ":delete",
	}
}

func camel(value string) string {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == '_' || r == '-'
	})
	var out strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		runes := []rune(part)
		out.WriteRune(unicode.ToUpper(runes[0]))
		out.WriteString(string(runes[1:]))
	}
	return out.String()
}

func lowerFirst(value string) string {
	runes := []rune(value)
	if len(runes) == 0 {
		return ""
	}
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}
