package gateway

import "testing"

func TestCompileInlinePolicies(t *testing.T) {
	compiler := NewCompiler()
	route := Route{
		Namespace: "storefront",
		Name:      "checkout",
		Policies: []Policy{
			{Name: "session", Kind: PolicyAuthenticate},
			{Name: "limit", Kind: PolicyRateLimit, Config: map[string]string{"requests": "100"}},
		},
	}

	plan, err := compiler.Compile(route)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	if plan.Route != "storefront/checkout" {
		t.Fatalf("plan route = %q", plan.Route)
	}
	if got := len(plan.Steps); got != 2 {
		t.Fatalf("len(plan.Steps) = %d", got)
	}
	if plan.Steps[1].Config["requests"] != "100" {
		t.Fatalf("rate limit config was not copied")
	}
}

func TestCompileRejectsUnknownPolicy(t *testing.T) {
	compiler := NewCompiler()
	_, err := compiler.Compile(Route{
		Namespace: "storefront",
		Name:      "checkout",
		Policies:  []Policy{{Name: "mystery", Kind: "unknown"}},
	})
	if err == nil {
		t.Fatal("Compile() error = nil, want validation error")
	}
}

func TestCompileCopiesPolicyConfiguration(t *testing.T) {
	compiler := NewCompiler()
	config := map[string]string{"header": "x-tenant"}
	plan, err := compiler.Compile(Route{
		Namespace: "storefront",
		Name:      "checkout",
		Policies:  []Policy{{Name: "tag", Kind: PolicyHeaderRewrite, Config: config}},
	})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	config["header"] = "changed"
	if got := plan.Steps[0].Config["header"]; got != "x-tenant" {
		t.Fatalf("compiled config changed to %q", got)
	}
}
