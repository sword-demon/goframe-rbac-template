package generated

import (
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
)

type recordingBinder struct {
	controllers []any
}

func (b *recordingBinder) Bind(controllers ...any) *ghttp.RouterGroup {
	b.controllers = append(b.controllers, controllers...)
	return nil
}

func TestBindPassesRegisteredControllers(t *testing.T) {
	original := registry
	t.Cleanup(func() { registry = original })
	registry = nil

	first := struct{ Name string }{"first"}
	second := struct{ Name string }{"second"}
	Register(first)
	Register(second)

	binder := &recordingBinder{}
	Bind(binder)

	if len(binder.controllers) != 2 {
		t.Fatalf("controllers = %d, want 2", len(binder.controllers))
	}
	if binder.controllers[0] != first || binder.controllers[1] != second {
		t.Fatalf("controllers = %#v, want [first second]", binder.controllers)
	}
}

func TestBindWithoutControllersIsNoop(t *testing.T) {
	original := registry
	t.Cleanup(func() { registry = original })
	registry = nil

	binder := &recordingBinder{}
	Bind(binder)

	if len(binder.controllers) != 0 {
		t.Fatalf("controllers = %#v, want none", binder.controllers)
	}
}

// initFixtureController stands in for a generated module: it registers itself
// from init, exactly as generated code will, with no edit to cmd.go.
type initFixtureController struct{}

func init() { Register(&initFixtureController{}) }

func TestInitRegisteredFixtureReachesBinder(t *testing.T) {
	binder := &recordingBinder{}
	Bind(binder)

	for _, controller := range binder.controllers {
		if _, ok := controller.(*initFixtureController); ok {
			return
		}
	}
	t.Fatalf("controllers = %#v, want the init-registered fixture", binder.controllers)
}
