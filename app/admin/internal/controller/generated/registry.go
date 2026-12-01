// Package generated is the registration point for code-generated controllers.
// A generated module lives in this package and calls Register from init, so
// adding a module never edits the central route list.
package generated

import "github.com/gogf/gf/v2/net/ghttp"

// Binder is the part of a router group the registry needs. Keeping it an
// interface lets the registry be tested without binding a real server.
type Binder interface {
	Bind(controllers ...any) *ghttp.RouterGroup
}

var registry []any

// Register appends controllers to the generated-module registry. Generated
// files call it from init.
func Register(controllers ...any) {
	registry = append(registry, controllers...)
}

// Bind hands every registered controller to the router group. It is a no-op
// while no generated module exists.
func Bind(binder Binder) {
	if len(registry) == 0 {
		return
	}
	binder.Bind(registry...)
}
