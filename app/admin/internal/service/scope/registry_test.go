package scope

import "testing"

func init() {
	// Generated modules register from init and cannot return the duplicate
	// error, so a collision must fail loudly at startup.
	if err := registerScope(Resource("codegen_init_fixture"), resourceScope{table: "biz_init"}); err != nil {
		panic(err)
	}
}

func TestInitRegisteredScopeIsVisible(t *testing.T) {
	t.Cleanup(func() { delete(resourceScopes, Resource("codegen_init_fixture")) })

	descriptor, ok := lookupScope(Resource("codegen_init_fixture"))
	if !ok {
		t.Fatal("init-registered resource was not found")
	}
	if descriptor.table != "biz_init" {
		t.Fatalf("table = %q, want %q", descriptor.table, "biz_init")
	}
}

func TestRegisterScopeAddsResource(t *testing.T) {
	resource := Resource("codegen_test")
	t.Cleanup(func() { delete(resourceScopes, resource) })

	descriptor := resourceScope{
		table:           "biz_demo",
		idColumn:        "id",
		selfColumn:      "created_by",
		deptOwnerTable:  "biz_demo_dept",
		deptOwnerColumn: "demo_id",
		deptColumn:      "dept_id",
	}

	if err := registerScope(resource, descriptor); err != nil {
		t.Fatalf("register scope: %v", err)
	}
	got, ok := lookupScope(resource)
	if !ok {
		t.Fatal("registered resource was not found")
	}
	if got != descriptor {
		t.Fatalf("descriptor = %+v, want %+v", got, descriptor)
	}
}

func TestRegisterScopeRejectsDuplicate(t *testing.T) {
	resource := Resource("codegen_duplicate")
	t.Cleanup(func() { delete(resourceScopes, resource) })

	if err := registerScope(resource, resourceScope{}); err != nil {
		t.Fatalf("first register: %v", err)
	}
	if err := registerScope(resource, resourceScope{}); err == nil {
		t.Fatal("duplicate registration should return an error")
	}
}

func TestLookupScopeUnknownResource(t *testing.T) {
	if _, ok := lookupScope(Resource("codegen_missing")); ok {
		t.Fatal("unknown resource should not resolve")
	}
}
