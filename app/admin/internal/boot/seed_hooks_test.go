package boot

import (
	"context"
	"errors"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
)

func TestRunGeneratedSeedersRunsInOrder(t *testing.T) {
	original := generatedSeeders
	t.Cleanup(func() { generatedSeeders = original })

	var calls []string
	generatedSeeders = []generatedSeeder{
		func(context.Context, gdb.TX) error {
			calls = append(calls, "first")
			return nil
		},
		func(context.Context, gdb.TX) error {
			calls = append(calls, "second")
			return nil
		},
	}

	if err := runGeneratedSeeders(context.Background(), nil); err != nil {
		t.Fatalf("run generated seeders: %v", err)
	}
	if len(calls) != 2 || calls[0] != "first" || calls[1] != "second" {
		t.Fatalf("calls = %v, want [first second]", calls)
	}
}

var initSeederCalls int

func init() {
	RegisterSeeder(func(context.Context, gdb.TX) error {
		initSeederCalls++
		return nil
	})
}

func TestInitRegisteredSeederRuns(t *testing.T) {
	before := initSeederCalls

	if err := runGeneratedSeeders(context.Background(), nil); err != nil {
		t.Fatalf("run generated seeders: %v", err)
	}
	if initSeederCalls != before+1 {
		t.Fatalf("init seeder calls = %d, want %d", initSeederCalls, before+1)
	}
}

func TestRegisterSeederAppends(t *testing.T) {
	original := generatedSeeders
	t.Cleanup(func() { generatedSeeders = original })
	generatedSeeders = nil

	called := false
	RegisterSeeder(func(context.Context, gdb.TX) error {
		called = true
		return nil
	})

	if err := runGeneratedSeeders(context.Background(), nil); err != nil {
		t.Fatalf("run generated seeders: %v", err)
	}
	if !called {
		t.Fatal("registered seeder did not run")
	}
}

func TestRunGeneratedSeedersStopsOnError(t *testing.T) {
	original := generatedSeeders
	t.Cleanup(func() { generatedSeeders = original })

	wantErr := errors.New("seed failed")
	calledAfterFailure := false
	generatedSeeders = []generatedSeeder{
		func(context.Context, gdb.TX) error { return wantErr },
		func(context.Context, gdb.TX) error {
			calledAfterFailure = true
			return nil
		},
	}

	err := runGeneratedSeeders(context.Background(), nil)

	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	if calledAfterFailure {
		t.Fatal("seeder after the failing one should not run")
	}
}
