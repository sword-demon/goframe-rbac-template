// Package health serves the scheduler's two probes.
//
// Liveness only says the process is running: a scheduler that cannot reach the
// database is still alive, and killing it would not fix anything. Readiness says
// the process can do its job right now, which needs both the database and a
// scheduling loop that is actually looping.
package health

import (
	"math"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// MaxHeartbeatAge is how stale the scheduling loop may be before the process
// reports itself unready (spec decision 13).
const MaxHeartbeatAge = 30 * time.Second

// State records how recently the scheduling loop completed a round.
type State struct {
	heartbeat atomic.Int64
}

// NewState creates a state whose clock starts now, so a freshly started process is
// ready as soon as its first round completes instead of first reporting stale.
func NewState() *State {
	state := &State{}
	state.Touch()
	return state
}

// Touch records a scheduling round.
func (s *State) Touch() {
	s.heartbeat.Store(time.Now().UnixNano())
}

// Age returns how long ago the scheduling loop last ran.
func (s *State) Age() time.Duration {
	last := s.heartbeat.Load()
	if last == 0 {
		return time.Duration(math.MaxInt64)
	}
	return time.Since(time.Unix(0, last))
}

// Handler answers the probes.
type Handler struct {
	state *State
}

// NewHandler creates the probe handler for state.
func NewHandler(state *State) *Handler {
	return &Handler{state: state}
}

// Liveness answers /healthz: the process is up and serving.
func (h *Handler) Liveness(r *ghttp.Request) {
	r.Response.WriteJson(g.Map{"status": "ok"})
}

// Readiness answers /readyz: the database answers and the scheduling loop is
// fresh. Anything else is a 503 with the reason, so Compose and an operator see
// the same explanation.
func (h *Handler) Readiness(r *ghttp.Request) {
	ctx := r.Context()
	if err := g.DB().PingMaster(); err != nil {
		g.Log().Warningf(ctx, "job: /readyz is failing because the database is unreachable: %v", err)
		writeUnavailable(r, "database is unreachable")
		return
	}
	if age := h.state.Age(); age > MaxHeartbeatAge {
		g.Log().Warningf(ctx, "job: /readyz is failing because the scheduler loop last ran %s ago", age.Round(time.Second))
		writeUnavailable(r, "scheduler loop has not run recently")
		return
	}
	r.Response.WriteJson(g.Map{"status": "ready"})
}

func writeUnavailable(r *ghttp.Request, reason string) {
	r.Response.Status = http.StatusServiceUnavailable
	r.Response.WriteJson(g.Map{"status": "unavailable", "reason": reason})
}
