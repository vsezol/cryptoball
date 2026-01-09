package scanner

import "fmt"

type Registry struct {
	scanners map[Chain]Scanner
}

func NewRegistry() *Registry {
	return &Registry{
		scanners: make(map[Chain]Scanner),
	}
}

func (r *Registry) Register(s Scanner) {
	r.scanners[s.Chain()] = s
}

func (r *Registry) Get(chain Chain) (Scanner, error) {
	s, ok := r.scanners[chain]
	if !ok {
		return nil, fmt.Errorf("no scanner registered for chain: %s", chain)
	}
	return s, nil
}

func (r *Registry) SupportedChains() []Chain {
	chains := make([]Chain, 0, len(r.scanners))
	for chain := range r.scanners {
		chains = append(chains, chain)
	}
	return chains
}
