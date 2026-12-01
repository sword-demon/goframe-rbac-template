package task

import (
	"context"
	"strings"
	"testing"
)

func noopHandler(context.Context) (string, error) { return "", nil }

func definition(code string) Definition {
	return Definition{
		Code:           code,
		Name:           code,
		DefaultCron:    "* * * * *",
		DefaultTimeout: 60,
		DefaultOverlap: "skip",
		PermissionCode: "job:run",
		Handler:        noopHandler,
	}
}

func TestRegisterRejectsDuplicateCode(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(definition("system.heartbeat")); err != nil {
		t.Fatalf("first Register: %v", err)
	}
	err := registry.Register(definition("system.heartbeat"))
	if err == nil {
		t.Fatal("Register with a duplicate code returned no error")
	}
	if !strings.Contains(err.Error(), "registered twice") {
		t.Fatalf("error = %v, want it to mention the duplicate registration", err)
	}
	if got := len(registry.Definitions()); got != 1 {
		t.Fatalf("Definitions() = %d entries, want 1", got)
	}
}

func TestMustRegisterPanicsOnDuplicateCode(t *testing.T) {
	registry := NewRegistry()
	registry.MustRegister(definition("system.heartbeat"))
	defer func() {
		if recover() == nil {
			t.Fatal("MustRegister with a duplicate code did not panic")
		}
	}()
	registry.MustRegister(definition("system.heartbeat"))
}

func TestRegisterAppliesDefaults(t *testing.T) {
	registry := NewRegistry()
	def := definition("system.heartbeat")
	def.DefaultTimeout = 0
	def.DefaultOverlap = ""
	registry.MustRegister(def)

	stored, ok := registry.Lookup("system.heartbeat")
	if !ok {
		t.Fatal("Lookup did not find the registered task")
	}
	if stored.DefaultTimeout != 300 {
		t.Fatalf("DefaultTimeout = %d, want the 300 s default", stored.DefaultTimeout)
	}
	if stored.DefaultOverlap != "skip" {
		t.Fatalf("DefaultOverlap = %q, want the skip default", stored.DefaultOverlap)
	}
}

func TestRegisterRejectsMalformedDefinitions(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Definition)
	}{
		{name: "empty code", mutate: func(d *Definition) { d.Code = " " }},
		{name: "empty name", mutate: func(d *Definition) { d.Name = "" }},
		{name: "empty cron", mutate: func(d *Definition) { d.DefaultCron = "" }},
		{name: "nil handler", mutate: func(d *Definition) { d.Handler = nil }},
		{name: "unknown overlap", mutate: func(d *Definition) { d.DefaultOverlap = "queue" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			def := definition("system.heartbeat")
			tc.mutate(&def)
			if err := NewRegistry().Register(def); err == nil {
				t.Fatalf("Register(%+v) returned no error", def)
			}
		})
	}
}

func TestClampTimeout(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{name: "zero falls back to the default", in: 0, want: 300},
		{name: "below the minimum", in: 3, want: 10},
		{name: "in range", in: 120, want: 120},
		{name: "above the maximum", in: 7200, want: 3600},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClampTimeout(tc.in); got != tc.want {
				t.Fatalf("ClampTimeout(%d) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestDefinitionsAreOrderedByCode(t *testing.T) {
	registry := NewRegistry()
	registry.MustRegister(definition("system.job_runs.cleanup"))
	registry.MustRegister(definition("system.heartbeat"))

	definitions := registry.Definitions()
	if len(definitions) != 2 {
		t.Fatalf("Definitions() = %d entries, want 2", len(definitions))
	}
	if definitions[0].Code != "system.heartbeat" || definitions[1].Code != "system.job_runs.cleanup" {
		t.Fatalf("Definitions() = [%s %s], want them ordered by code", definitions[0].Code, definitions[1].Code)
	}
}
