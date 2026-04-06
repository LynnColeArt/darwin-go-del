package tools

import (
	"context"
	"fmt"
	"sort"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
)

type Registry struct {
	tools map[string]Tool
}

func NewRegistry(tools ...Tool) *Registry {
	index := make(map[string]Tool, len(tools))
	for _, tool := range tools {
		index[tool.Spec().Name] = tool
	}
	return &Registry{tools: index}
}

func (r *Registry) SpecsForBundle(bundle agent.ToolBundle) ([]Spec, error) {
	if r == nil {
		return nil, fmt.Errorf("tool registry is required")
	}
	specs := make([]Spec, 0, len(bundle.Tools))
	for _, tool := range bundle.Tools {
		registered, ok := r.tools[tool.Name]
		if !ok {
			return nil, fmt.Errorf("tool %q is not registered", tool.Name)
		}
		spec := registered.Spec()
		spec.ReadOnly = tool.ReadOnly
		if tool.Description != "" {
			spec.Description = tool.Description
		}
		specs = append(specs, spec)
	}
	sort.Slice(specs, func(i, j int) bool {
		return specs[i].Name < specs[j].Name
	})
	return specs, nil
}

func (r *Registry) Invoke(ctx context.Context, name string, input map[string]any) (Result, error) {
	if r == nil {
		return Result{}, fmt.Errorf("tool registry is required")
	}
	tool, ok := r.tools[name]
	if !ok {
		return Result{}, fmt.Errorf("tool %q is not registered", name)
	}
	return tool.Invoke(ctx, input)
}
