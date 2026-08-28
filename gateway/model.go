package gateway

import "fmt"

type PolicyKind string

const (
	PolicyAuthenticate  PolicyKind = "authenticate"
	PolicyRateLimit     PolicyKind = "rate-limit"
	PolicyHeaderRewrite PolicyKind = "header-rewrite"
	PolicyAudit         PolicyKind = "audit"
)

type Policy struct {
	Name   string
	Kind   PolicyKind
	Config map[string]string
}

func (p Policy) validate() error {
	if p.Name == "" {
		return fmt.Errorf("policy name is required")
	}
	switch p.Kind {
	case PolicyAuthenticate, PolicyRateLimit, PolicyHeaderRewrite, PolicyAudit:
		return nil
	default:
		return fmt.Errorf("unsupported policy kind %q", p.Kind)
	}
}

type Route struct {
	Namespace string
	Name      string
	Bundles   []BundleRef
	Policies  []Policy
}

func (r Route) key() string {
	return r.Namespace + "/" + r.Name
}

type Step struct {
	Name         string
	Kind         PolicyKind
	Config       map[string]string
	SourceBundle string `json:"sourceBundle,omitempty"`
}

type Plan struct {
	Route string
	Steps []Step
}

type BundleRef struct {
	Name string
}

type PolicyBundle struct {
	Namespace string
	Name      string
	Revision  uint64
	Policies  []Policy
}

type bundleID struct {
	namespace string
	name      string
}

func (b PolicyBundle) id() bundleID {
	return bundleID{namespace: b.Namespace, name: b.Name}
}

func (b PolicyBundle) key() string {
	return b.Namespace + "/" + b.Name
}
