package gateway

import (
	"maps"
	"sort"
)

func buildExecutionPlan(steps []Step) []Step {
	planned := cloneSteps(steps)
	sort.SliceStable(planned, func(i, j int) bool {
		return phase(planned[i].Kind) < phase(planned[j].Kind)
	})

	coalesced := planned[:0]
	for _, step := range planned {
		if len(coalesced) > 0 && equivalentStep(coalesced[len(coalesced)-1], step) {
			continue
		}
		coalesced = append(coalesced, step)
	}
	return coalesced
}

func phase(kind PolicyKind) int {
	switch kind {
	case PolicyAuthenticate:
		return 0
	case PolicyRateLimit:
		return 1
	case PolicyHeaderRewrite:
		return 2
	case PolicyAudit:
		return 3
	default:
		return 4
	}
}

func equivalentStep(left, right Step) bool {
	return left.Name == right.Name &&
		left.Kind == right.Kind &&
		left.SourceBundle == right.SourceBundle &&
		maps.Equal(left.Config, right.Config)
}
