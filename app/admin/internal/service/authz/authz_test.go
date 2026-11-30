package authz

import (
	"context"
	"errors"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/policy"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

type fakePolicy struct {
	enforce    bool
	enforceErr error
	hasRole    bool
	hasRoleErr error
}

func (f fakePolicy) Enforce(context.Context, int64, string) (bool, error) {
	return f.enforce, f.enforceErr
}

func (f fakePolicy) HasRole(context.Context, int64, string) (bool, error) {
	return f.hasRole, f.hasRoleErr
}

type fakeAudit struct {
	events []audit.Event
	err    error
}

func (f *fakeAudit) Record(_ context.Context, event audit.Event) error {
	if f.err != nil {
		return f.err
	}
	f.events = append(f.events, event)
	return nil
}

func useDeps(t *testing.T, p policyChecker, a auditRecorder) {
	t.Helper()
	oldPolicy, oldAudit := policyService, auditService
	policyService, auditService = p, a
	t.Cleanup(func() {
		policyService, auditService = oldPolicy, oldAudit
	})
}

func authenticatedContext() context.Context {
	return reqctx.WithUser(context.Background(), &reqctx.User{ID: 7, Username: "alice"})
}

func errorCode(err error) int {
	if err == nil {
		return 0
	}
	return gerror.Code(err).Code()
}

func TestCanRequiresUserAndPolicy(t *testing.T) {
	useDeps(t, fakePolicy{enforce: true}, nil)
	if _, err := Can(context.Background(), "user:list"); errorCode(err) != consts.CodeTokenInvalid.Code() {
		t.Fatalf("unauthenticated code = %d, want %d", errorCode(err), consts.CodeTokenInvalid.Code())
	}

	useDeps(t, nil, nil)
	if _, err := Can(authenticatedContext(), "user:list"); errorCode(err) != consts.CodeInternalError.Code() {
		t.Fatalf("uninitialized policy code = %d, want %d", errorCode(err), consts.CodeInternalError.Code())
	}

	useDeps(t, fakePolicy{enforce: true}, nil)
	allowed, err := Can(authenticatedContext(), "user:list")
	if err != nil || !allowed {
		t.Fatalf("allowed = %v, err = %v, want true, nil", allowed, err)
	}

	useDeps(t, fakePolicy{enforce: false}, nil)
	allowed, err = Can(authenticatedContext(), "user:list")
	if err != nil || allowed {
		t.Fatalf("allowed = %v, err = %v, want false, nil", allowed, err)
	}
}

func TestRequireDeniesAndAudits(t *testing.T) {
	sink := &fakeAudit{}
	useDeps(t, fakePolicy{enforce: false}, sink)

	err := Require(authenticatedContext(), "role:list")
	if errorCode(err) != consts.CodeForbidden.Code() {
		t.Fatalf("code = %d, want %d", errorCode(err), consts.CodeForbidden.Code())
	}
	if len(sink.events) != 1 {
		t.Fatalf("audit events = %d, want 1", len(sink.events))
	}
	event := sink.events[0]
	if event.Action != "authz.deny" || event.Resource != "role:list" || event.Result != "failure" {
		t.Fatalf("unexpected audit event: %+v", event)
	}
	detail, ok := event.Detail.(map[string]string)
	if !ok || detail["resourceType"] != "permission" {
		t.Fatalf("unexpected audit detail: %#v", event.Detail)
	}
}

func TestRequireAllowsWithoutAudit(t *testing.T) {
	sink := &fakeAudit{}
	useDeps(t, fakePolicy{enforce: true}, sink)
	if err := Require(authenticatedContext(), "role:list"); err != nil {
		t.Fatalf("Require: %v", err)
	}
	if len(sink.events) != 0 {
		t.Fatalf("audit events = %d, want 0", len(sink.events))
	}
}

func TestRequireSuperAdminDeniesAndAudits(t *testing.T) {
	sink := &fakeAudit{}
	useDeps(t, fakePolicy{hasRole: false}, sink)

	err := RequireSuperAdmin(authenticatedContext())
	if errorCode(err) != consts.CodeForbidden.Code() {
		t.Fatalf("code = %d, want %d", errorCode(err), consts.CodeForbidden.Code())
	}
	if len(sink.events) != 1 {
		t.Fatalf("audit events = %d, want 1", len(sink.events))
	}
	event := sink.events[0]
	if event.Resource != policy.SuperAdminRole || event.Result != "failure" {
		t.Fatalf("unexpected audit event: %+v", event)
	}
	detail, ok := event.Detail.(map[string]string)
	if !ok || detail["resourceType"] != "role" {
		t.Fatalf("unexpected audit detail: %#v", event.Detail)
	}
}

func TestRequireSuperAdminAllows(t *testing.T) {
	sink := &fakeAudit{}
	useDeps(t, fakePolicy{hasRole: true}, sink)
	if err := RequireSuperAdmin(authenticatedContext()); err != nil {
		t.Fatalf("RequireSuperAdmin: %v", err)
	}
	if len(sink.events) != 0 {
		t.Fatalf("audit events = %d, want 0", len(sink.events))
	}
}

func TestRequireSuperAdminReturnsPolicyError(t *testing.T) {
	sink := &fakeAudit{}
	useDeps(t, fakePolicy{hasRoleErr: errors.New("db down")}, sink)
	if err := RequireSuperAdmin(authenticatedContext()); err == nil {
		t.Fatal("policy error should be returned")
	}
	if len(sink.events) != 0 {
		t.Fatalf("policy error must not be audited as denial; events = %d", len(sink.events))
	}
}

func TestIsSuperAdmin(t *testing.T) {
	useDeps(t, fakePolicy{hasRole: true}, nil)
	if allowed, err := IsSuperAdmin(authenticatedContext()); err != nil || !allowed {
		t.Fatalf("allowed = %v, err = %v, want true, nil", allowed, err)
	}

	useDeps(t, fakePolicy{hasRole: false}, nil)
	if allowed, err := IsSuperAdmin(authenticatedContext()); err != nil || allowed {
		t.Fatalf("allowed = %v, err = %v, want false, nil", allowed, err)
	}

	wantErr := errors.New("db down")
	useDeps(t, fakePolicy{hasRoleErr: wantErr}, nil)
	if _, err := IsSuperAdmin(authenticatedContext()); !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
}

func TestRequireWithoutAuditService(t *testing.T) {
	useDeps(t, fakePolicy{enforce: false}, nil)
	if err := Require(authenticatedContext(), "role:list"); errorCode(err) != consts.CodeForbidden.Code() {
		t.Fatalf("code = %d, want %d", errorCode(err), consts.CodeForbidden.Code())
	}
}

func TestRequireSurvivesAuditFailure(t *testing.T) {
	useDeps(t, fakePolicy{enforce: false}, &fakeAudit{err: errors.New("sink down")})
	if err := Require(authenticatedContext(), "role:list"); errorCode(err) != consts.CodeForbidden.Code() {
		t.Fatalf("code = %d, want %d", errorCode(err), consts.CodeForbidden.Code())
	}
}
