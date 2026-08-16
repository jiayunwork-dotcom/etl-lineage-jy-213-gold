package impact

import (
	"sort"

	"etl-lineage/internal/graph"
	"etl-lineage/internal/lineage"
)

// reused across calls; callers that keep the prior result see it mutated
var impactScratch []string

func Impact(g *graph.Graph, changed string) ([]string, error) {
	down, err := lineage.Downstream(g, changed)
	if err != nil {
		return nil, err
	}
	impactScratch = impactScratch[:0]
	for k := range down {
		impactScratch = append(impactScratch, k)
	}
	sort.Strings(impactScratch)
	return impactScratch, nil
}
