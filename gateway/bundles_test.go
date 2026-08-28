package gateway

import "testing"

func TestCompilePolicyBundleAndInlinePoliciesByPhase(t *testing.T) {
	registry := NewBundleRegistry()
	registry.Upsert(PolicyBundle{
		Namespace: "storefront",
		Name:      "standard",
		Policies: []Policy{
			{Name: "trace", Kind: PolicyAudit},
			{Name: "session", Kind: PolicyAuthenticate},
		},
	})
	compiler := NewCompiler(registry)

	plan, err := compiler.Compile(Route{
		Namespace: "storefront",
		Name:      "checkout",
		Bundles:   []BundleRef{{Name: "standard"}},
		Policies:  []Policy{{Name: "limit", Kind: PolicyRateLimit}},
	})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	want := []PolicyKind{PolicyAuthenticate, PolicyRateLimit, PolicyAudit}
	for i, kind := range want {
		if plan.Steps[i].Kind != kind {
			t.Fatalf("step %d kind = %q, want %q", i, plan.Steps[i].Kind, kind)
		}
	}
	if got := plan.Steps[0].SourceBundle; got != "storefront/standard" {
		t.Fatalf("bundle step source = %q, want storefront/standard", got)
	}
	if got := plan.Steps[1].SourceBundle; got != "" {
		t.Fatalf("inline step source = %q, want empty", got)
	}
}

func TestCompileUsesLatestBundleRevision(t *testing.T) {
	registry := NewBundleRegistry()
	registry.Upsert(PolicyBundle{
		Namespace: "storefront",
		Name:      "standard",
		Policies:  []Policy{{Name: "session-v1", Kind: PolicyAuthenticate}},
	})
	compiler := NewCompiler(registry)
	route := Route{Namespace: "storefront", Name: "checkout", Bundles: []BundleRef{{Name: "standard"}}}

	first, err := compiler.Compile(route)
	if err != nil {
		t.Fatalf("first Compile() error = %v", err)
	}
	registry.Upsert(PolicyBundle{
		Namespace: "storefront",
		Name:      "standard",
		Policies:  []Policy{{Name: "session-v2", Kind: PolicyAuthenticate}},
	})
	second, err := compiler.Compile(route)
	if err != nil {
		t.Fatalf("second Compile() error = %v", err)
	}

	if first.Steps[0].Name != "session-v1" || second.Steps[0].Name != "session-v2" {
		t.Fatalf("bundle revisions were not refreshed: first=%q second=%q", first.Steps[0].Name, second.Steps[0].Name)
	}
}

func TestCompileCoalescesEquivalentWork(t *testing.T) {
	compiler := NewCompiler()
	policy := Policy{
		Name:   "normalize-forwarded-host",
		Kind:   PolicyHeaderRewrite,
		Config: map[string]string{"header": "x-forwarded-host", "value": "lowercase"},
	}

	plan, err := compiler.Compile(Route{
		Namespace: "storefront",
		Name:      "checkout",
		Policies:  []Policy{policy, policy},
	})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	if got := len(plan.Steps); got != 1 {
		t.Fatalf("len(plan.Steps) = %d, want coalesced length 1", got)
	}
}

func TestCompilePreservesEquivalentPoliciesFromDifferentBundles(t *testing.T) {
	registry := NewBundleRegistry()
	policy := Policy{Name: "session", Kind: PolicyAuthenticate}
	registry.Upsert(PolicyBundle{Namespace: "storefront", Name: "standard", Policies: []Policy{policy}})
	registry.Upsert(PolicyBundle{Namespace: "storefront", Name: "payments", Policies: []Policy{policy}})
	compiler := NewCompiler(registry)

	plan, err := compiler.Compile(Route{
		Namespace: "storefront",
		Name:      "checkout",
		Bundles:   []BundleRef{{Name: "standard"}, {Name: "payments"}},
	})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	if got := len(plan.Steps); got != 2 {
		t.Fatalf("len(plan.Steps) = %d, want 2 provenance-distinct steps", got)
	}
	if plan.Steps[0].SourceBundle == plan.Steps[1].SourceBundle {
		t.Fatalf("bundle sources unexpectedly match: %q", plan.Steps[0].SourceBundle)
	}
}

func TestBundleReferencesAreNamespaceLocal(t *testing.T) {
	registry := NewBundleRegistry()
	registry.Upsert(PolicyBundle{
		Namespace: "storefront",
		Name:      "standard",
		Policies:  []Policy{{Name: "storefront-session", Kind: PolicyAuthenticate}},
	})
	compiler := NewCompiler(registry)

	_, err := compiler.Compile(Route{
		Namespace: "backoffice",
		Name:      "reports",
		Bundles:   []BundleRef{{Name: "standard"}},
	})
	if err == nil {
		t.Fatal("Compile() error = nil, want missing namespace-local bundle")
	}
}

func TestDeletedBundleCannotBeResolved(t *testing.T) {
	registry := NewBundleRegistry()
	registry.Upsert(PolicyBundle{
		Namespace: "storefront",
		Name:      "temporary",
		Policies:  []Policy{{Name: "session", Kind: PolicyAuthenticate}},
	})
	if deleted := registry.Delete("storefront", "temporary"); !deleted {
		t.Fatal("Delete() = false, want true")
	}

	compiler := NewCompiler(registry)
	_, err := compiler.Compile(Route{
		Namespace: "storefront",
		Name:      "checkout",
		Bundles:   []BundleRef{{Name: "temporary"}},
	})
	if err == nil {
		t.Fatal("Compile() error = nil after bundle deletion")
	}
}

func TestRecreatedBundleDoesNotReuseDeletedCacheEntry(t *testing.T) {
	registry := NewBundleRegistry()
	registry.Upsert(PolicyBundle{
		Namespace: "storefront",
		Name:      "temporary",
		Policies:  []Policy{{Name: "session-v1", Kind: PolicyAuthenticate}},
	})
	compiler := NewCompiler(registry)
	route := Route{Namespace: "storefront", Name: "checkout", Bundles: []BundleRef{{Name: "temporary"}}}
	if _, err := compiler.Compile(route); err != nil {
		t.Fatalf("first Compile() error = %v", err)
	}

	registry.Delete("storefront", "temporary")
	recreated := registry.Upsert(PolicyBundle{
		Namespace: "storefront",
		Name:      "temporary",
		Policies:  []Policy{{Name: "session-v2", Kind: PolicyAuthenticate}},
	})
	plan, err := compiler.Compile(route)
	if err != nil {
		t.Fatalf("Compile() after recreation error = %v", err)
	}
	if recreated.Revision != 2 || plan.Steps[0].Name != "session-v2" {
		t.Fatalf("recreated revision=%d step=%q, want revision=2 step=session-v2", recreated.Revision, plan.Steps[0].Name)
	}
}

func TestUpsertReturnValueDoesNotAliasRegistryState(t *testing.T) {
	registry := NewBundleRegistry()
	stored := registry.Upsert(PolicyBundle{
		Namespace: "storefront",
		Name:      "standard",
		Policies: []Policy{{
			Name: "tag", Kind: PolicyHeaderRewrite,
			Config: map[string]string{"value": "original"},
		}},
	})
	stored.Policies[0].Config["value"] = "mutated"

	resolved, ok := registry.Resolve("storefront", "standard")
	if !ok {
		t.Fatal("Resolve() = false")
	}
	if got := resolved.Policies[0].Config["value"]; got != "original" {
		t.Fatalf("registry config = %q, want original", got)
	}
}
