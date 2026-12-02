package boot

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
)

// generatedSeeder is one code-generated module's contribution to the seed
// transaction. Generated files register themselves from init, so they never
// touch the slice directly.
type generatedSeeder func(ctx context.Context, tx gdb.TX) error

var generatedSeeders []generatedSeeder

// RegisterSeeder appends a seeder. Generated module files call it from init;
// integration tests use it to prove the hook and insert fixture rows.
func RegisterSeeder(seeder func(ctx context.Context, tx gdb.TX) error) {
	generatedSeeders = append(generatedSeeders, seeder)
}

// runGeneratedSeeders executes every registered seeder in order inside the
// baseline transaction. The first error aborts the whole seed.
func runGeneratedSeeders(ctx context.Context, tx gdb.TX) error {
	for _, seeder := range generatedSeeders {
		if err := seeder(ctx, tx); err != nil {
			return err
		}
	}
	return nil
}
