package github

import (
	"context"
	"slices"

	"github.com/google/go-github/v85/github"
)

// PropertyFilter requires an exact match for a GitHub repository custom property.
type PropertyFilter struct {
	Name  string
	Value string
}

func (f PropertyFilter) matches(value any) bool {
	switch v := value.(type) {
	case string:
		return v == f.Value
	case []any: // Multi-select values in repository responses.
		return slices.Contains(v, any(f.Value))
	case []string: // The custom properties endpoint decodes arrays into []string.
		return slices.Contains(v, f.Value)
	default:
		return false
	}
}

func (g *Github) matchesProperties(ctx context.Context, repo *github.Repository) (bool, error) {
	properties := repo.CustomProperties
	// Search results can omit custom_properties. An explicit empty map, on
	// the other hand, already tells us that no property matches.
	if properties == nil {
		owner := repo.GetOwner()
		if owner.GetType() == "User" {
			return false, nil
		}
		values, _, err := retry(ctx, func() ([]*github.CustomPropertyValue, *github.Response, error) {
			return g.ghClient.Repositories.GetAllCustomPropertyValues(ctx, owner.GetLogin(), repo.GetName())
		})
		if err != nil {
			return false, err
		}
		properties = make(map[string]any, len(values))
		for _, value := range values {
			properties[value.PropertyName] = value.Value
		}
	}

	for _, filter := range g.Properties {
		if !filter.matches(properties[filter.Name]) {
			return false, nil
		}
	}
	return true, nil
}
