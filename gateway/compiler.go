package gateway

import "fmt"

type Compiler struct{}

func NewCompiler() *Compiler {
	return &Compiler{}
}

func (c *Compiler) Compile(route Route) (Plan, error) {
	if route.Namespace == "" || route.Name == "" {
		return Plan{}, fmt.Errorf("route namespace and name are required")
	}

	steps := make([]Step, 0, len(route.Policies))
	for _, policy := range route.Policies {
		if err := policy.validate(); err != nil {
			return Plan{}, fmt.Errorf("route %s: %w", route.key(), err)
		}
		steps = append(steps, stepFromPolicy(policy))
	}

	return Plan{Route: route.key(), Steps: steps}, nil
}

func stepFromPolicy(policy Policy) Step {
	config := make(map[string]string, len(policy.Config))
	for key, value := range policy.Config {
		config[key] = value
	}
	return Step{Name: policy.Name, Kind: policy.Kind, Config: config}
}
