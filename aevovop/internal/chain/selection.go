package chain

import (
	"fmt"
	"sort"
)

// NodeStanding is a node's measured standing for selection: the reputation
// score on the published 0-100 scale and whether the node is online.
type NodeStanding struct {
	NodeID     string
	Reputation float64
	Online     bool
}

// SelectValidators orders online nodes by reputation and takes the top of
// that list, with the eligibility floor at 30.0 and the bounds of 3 and 21
// validators (record section 6; the same rule the consensus engine applies
// over the record store). Ties in reputation fall to the node id, so the
// selection is deterministic for a given standing set. want is clamped to
// MaxValidators; an error names the shortfall when fewer than
// MinValidators nodes are eligible.
func SelectValidators(nodes []NodeStanding, want int, config ChainConfig) ([]string, error) {
	eligible := make([]NodeStanding, 0, len(nodes))
	for _, n := range nodes {
		if n.Online && n.Reputation >= config.MinReputation {
			eligible = append(eligible, n)
		}
	}
	if len(eligible) < config.MinValidators {
		return nil, fmt.Errorf("insufficient eligible validators: %d online at reputation >= %g, need %d", len(eligible), config.MinReputation, config.MinValidators)
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		if eligible[i].Reputation != eligible[j].Reputation {
			return eligible[i].Reputation > eligible[j].Reputation
		}
		return eligible[i].NodeID < eligible[j].NodeID
	})
	count := want
	if count > config.MaxValidators {
		count = config.MaxValidators
	}
	if count > len(eligible) {
		count = len(eligible)
	}
	selected := make([]string, 0, count)
	for _, n := range eligible[:count] {
		selected = append(selected, n.NodeID)
	}
	return selected, nil
}
