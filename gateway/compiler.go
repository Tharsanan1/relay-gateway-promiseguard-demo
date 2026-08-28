package gateway

import (
	"fmt"
	"sync"
)

type Compiler struct {
	registry *BundleRegistry

	cacheMu sync.RWMutex
	cache   map[bundleID]cachedBundle
}

type cachedBundle struct {
	revision uint64
	steps    []Step
}

func NewCompiler(registries ...*BundleRegistry) *Compiler {
	registry := NewBundleRegistry()
	if len(registries) > 0 && registries[0] != nil {
		registry = registries[0]
	}
	return &Compiler{registry: registry, cache: make(map[bundleID]cachedBundle)}
}

func (c *Compiler) Compile(route Route) (Plan, error) {
	if route.Namespace == "" || route.Name == "" {
		return Plan{}, fmt.Errorf("route namespace and name are required")
	}

	steps := make([]Step, 0, len(route.Bundles)+len(route.Policies))
	for _, ref := range route.Bundles {
		bundle, ok := c.registry.Resolve(route.Namespace, ref.Name)
		if !ok {
			return Plan{}, fmt.Errorf("route %s: policy bundle %q not found", route.key(), ref.Name)
		}
		bundleSteps, err := c.compileBundle(bundle)
		if err != nil {
			return Plan{}, fmt.Errorf("route %s: %w", route.key(), err)
		}
		steps = append(steps, bundleSteps...)
	}
	for _, policy := range route.Policies {
		if err := policy.validate(); err != nil {
			return Plan{}, fmt.Errorf("route %s: %w", route.key(), err)
		}
		steps = append(steps, stepFromPolicy(policy))
	}

	return Plan{Route: route.key(), Steps: buildExecutionPlan(steps)}, nil
}

func (c *Compiler) compileBundle(bundle PolicyBundle) ([]Step, error) {
	id := bundle.id()
	c.cacheMu.RLock()
	cached, ok := c.cache[id]
	c.cacheMu.RUnlock()
	if ok && cached.revision == bundle.Revision {
		return cloneSteps(cached.steps), nil
	}

	steps := make([]Step, 0, len(bundle.Policies))
	for _, policy := range bundle.Policies {
		if err := policy.validate(); err != nil {
			return nil, fmt.Errorf("policy bundle %s: %w", bundle.key(), err)
		}
		step := stepFromPolicy(policy)
		step.SourceBundle = bundle.key()
		steps = append(steps, step)
	}

	c.cacheMu.Lock()
	c.cache[id] = cachedBundle{revision: bundle.Revision, steps: cloneSteps(steps)}
	c.cacheMu.Unlock()
	return steps, nil
}

func stepFromPolicy(policy Policy) Step {
	config := make(map[string]string, len(policy.Config))
	for key, value := range policy.Config {
		config[key] = value
	}
	return Step{Name: policy.Name, Kind: policy.Kind, Config: config}
}

func cloneSteps(steps []Step) []Step {
	cloned := make([]Step, 0, len(steps))
	for _, step := range steps {
		copy := stepFromPolicy(Policy{Name: step.Name, Kind: step.Kind, Config: step.Config})
		copy.SourceBundle = step.SourceBundle
		cloned = append(cloned, copy)
	}
	return cloned
}
