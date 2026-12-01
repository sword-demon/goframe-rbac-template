// Package task is the code registry of everything the scheduler may execute.
//
// There is no runtime registration path and no table of scripts: the executable
// bodies live here, compiled into the binary, and `sys_job` only stores their
// scheduling configuration (ADR-0022). Adding a task is therefore a code change
// plus a migration for its permission code, never a remote command.
package task

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
)

// Handler is the executable body of a task. It returns a short summary that is
// written to the execution record, so an operator can see what a run did without
// reading container logs. Handlers must honour ctx: it is cancelled when the task
// times out or the process shuts down.
type Handler func(ctx context.Context) (summary string, err error)

// Definition declares one class of task.
type Definition struct {
	// Code is the stable identity the database keys on, e.g.
	// `system.job_runs.cleanup`.
	Code string
	// Name is the display name the registry owns; an operator never edits it.
	Name string
	// DefaultCron is the 5-field UTC cron an inserted row starts with.
	DefaultCron string
	// DefaultTimeout is the execution timeout in seconds, clamped into
	// [MinTimeoutSeconds, MaxTimeoutSeconds].
	DefaultTimeout int
	// DefaultOverlap is the overlap policy an inserted row starts with.
	DefaultOverlap string
	// PermissionCode is what a caller needs to trigger this task manually.
	PermissionCode string
	// Handler is the executable body.
	Handler Handler
}

// normalized applies the documented defaults and rejects a definition the schema
// cannot represent. Duplicated or malformed definitions must fail at init rather
// than produce a job row nobody can explain.
func (d Definition) normalized() (Definition, error) {
	d.Code = strings.TrimSpace(d.Code)
	d.Name = strings.TrimSpace(d.Name)
	d.DefaultCron = strings.TrimSpace(d.DefaultCron)
	switch {
	case d.Code == "":
		return Definition{}, gerror.New("task: code must not be empty")
	case d.Name == "":
		return Definition{}, gerror.Newf("task %s: name must not be empty", d.Code)
	case d.DefaultCron == "":
		return Definition{}, gerror.Newf("task %s: default cron must not be empty", d.Code)
	case d.Handler == nil:
		return Definition{}, gerror.Newf("task %s: handler must not be nil", d.Code)
	}
	switch d.DefaultOverlap {
	case "":
		d.DefaultOverlap = consts.OverlapSkip
	case consts.OverlapSkip, consts.OverlapAllow:
	default:
		return Definition{}, gerror.Newf("task %s: unknown overlap policy %q", d.Code, d.DefaultOverlap)
	}
	if d.DefaultTimeout <= 0 {
		d.DefaultTimeout = consts.DefaultTimeoutSeconds
	}
	d.DefaultTimeout = ClampTimeout(d.DefaultTimeout)
	return d, nil
}

// ClampTimeout keeps an operator-entered timeout inside the supported range
// instead of letting a typo schedule a task that never times out.
func ClampTimeout(seconds int) int {
	if seconds <= 0 {
		return consts.DefaultTimeoutSeconds
	}
	if seconds < consts.MinTimeoutSeconds {
		return consts.MinTimeoutSeconds
	}
	if seconds > consts.MaxTimeoutSeconds {
		return consts.MaxTimeoutSeconds
	}
	return seconds
}

// Registry is a set of definitions keyed by code. Definitions() is sorted by
// code, so alignment and logs are deterministic between runs.
type Registry struct {
	mu          sync.Mutex
	definitions map[string]Definition
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{definitions: make(map[string]Definition)}
}

// Register adds def. It fails when the code is already registered or the
// definition is malformed: both are programming errors that would otherwise
// silently drop a task from the schedule or give it an unusable configuration.
func (r *Registry) Register(def Definition) error {
	normalized, err := def.normalized()
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.definitions[normalized.Code]; ok {
		return gerror.Newf("task %s is registered twice", normalized.Code)
	}
	r.definitions[normalized.Code] = normalized
	return nil
}

// MustRegister registers def and panics when it cannot, so a duplicate code stops
// the process at init instead of leaving a task unregistered.
func (r *Registry) MustRegister(def Definition) {
	if err := r.Register(def); err != nil {
		panic(err)
	}
}

// Definitions returns every registered definition ordered by code.
func (r *Registry) Definitions() []Definition {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Definition, 0, len(r.definitions))
	for _, def := range r.definitions {
		out = append(out, def)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// Lookup returns the definition registered under code.
func (r *Registry) Lookup(code string) (Definition, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	def, ok := r.definitions[code]
	return def, ok
}

// defaultRegistry is the process-wide registry the boot code fills.
var defaultRegistry = NewRegistry()

// Register adds a definition to the process-wide registry.
func Register(def Definition) error {
	return defaultRegistry.Register(def)
}

// MustRegister adds a definition to the process-wide registry and panics when it
// cannot.
func MustRegister(def Definition) {
	defaultRegistry.MustRegister(def)
}

// Definitions returns every definition registered in the process, ordered by
// code.
func Definitions() []Definition {
	return defaultRegistry.Definitions()
}

// Lookup returns the definition registered in the process under code.
func Lookup(code string) (Definition, bool) {
	return defaultRegistry.Lookup(code)
}
