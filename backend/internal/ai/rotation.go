package ai

import (
	"context"
	"fmt"
)

var providerOrder = []string{"claude", "openai", "gemini"}

type RotationProvider struct {
	providers map[string]Provider
	counter   int
}

func NewRotationProvider(apiKeys map[string]string) (*RotationProvider, error) {
	providers := make(map[string]Provider)
	for _, name := range providerOrder {
		key, ok := apiKeys[name]
		if !ok || key == "" {
			continue
		}
		p, err := NewProvider(name, key)
		if err != nil {
			return nil, fmt.Errorf("failed to create provider %s: %w", name, err)
		}
		providers[name] = p
	}
	if len(providers) == 0 {
		return nil, fmt.Errorf("no AI providers configured")
	}
	return &RotationProvider{providers: providers}, nil
}

func (r *RotationProvider) SetCounter(count int) {
	r.counter = count
}

func (r *RotationProvider) current() Provider {
	available := r.availableNames()
	idx := r.counter % len(available)
	return r.providers[available[idx]]
}

func (r *RotationProvider) availableNames() []string {
	var names []string
	for _, name := range providerOrder {
		if _, ok := r.providers[name]; ok {
			names = append(names, name)
		}
	}
	return names
}

func (r *RotationProvider) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	return r.current().Search(ctx, req)
}

func (r *RotationProvider) Summarize(ctx context.Context, req SummarizeRequest) (*SummarizeResponse, error) {
	resp, err := r.current().Summarize(ctx, req)
	if err == nil {
		r.counter++
	}
	return resp, err
}

func (r *RotationProvider) Name() string {
	return "rotation:" + r.current().Name()
}
