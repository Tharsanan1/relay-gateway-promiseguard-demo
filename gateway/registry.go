package gateway

import "sync"

type BundleRegistry struct {
	mu           sync.RWMutex
	bundles      map[bundleID]PolicyBundle
	lastRevision map[bundleID]uint64
}

func NewBundleRegistry() *BundleRegistry {
	return &BundleRegistry{
		bundles:      make(map[bundleID]PolicyBundle),
		lastRevision: make(map[bundleID]uint64),
	}
}

func (r *BundleRegistry) Upsert(bundle PolicyBundle) PolicyBundle {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := bundle.id()
	bundle.Revision = r.lastRevision[id] + 1
	bundle.Policies = clonePolicies(bundle.Policies)
	r.lastRevision[id] = bundle.Revision
	r.bundles[id] = bundle
	return cloneBundle(bundle)
}

func (r *BundleRegistry) Resolve(namespace, name string) (PolicyBundle, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	bundle, ok := r.bundles[bundleID{namespace: namespace, name: name}]
	if !ok {
		return PolicyBundle{}, false
	}
	return cloneBundle(bundle), true
}

func (r *BundleRegistry) Delete(namespace, name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := bundleID{namespace: namespace, name: name}
	if _, ok := r.bundles[id]; !ok {
		return false
	}
	delete(r.bundles, id)
	return true
}

func clonePolicies(policies []Policy) []Policy {
	cloned := make([]Policy, 0, len(policies))
	for _, policy := range policies {
		step := stepFromPolicy(policy)
		cloned = append(cloned, Policy{Name: step.Name, Kind: step.Kind, Config: step.Config})
	}
	return cloned
}

func cloneBundle(bundle PolicyBundle) PolicyBundle {
	bundle.Policies = clonePolicies(bundle.Policies)
	return bundle
}
