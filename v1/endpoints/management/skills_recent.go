package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/skills/recent"
)

// SkillsRecentEndpoint provides access to a skill is a reusable composition of provider and integration capabilities.
type SkillsRecentEndpoint struct {
	client *endpoint.Client
}

// NewSkillsRecentEndpoint creates a new SkillsRecentEndpoint.
func NewSkillsRecentEndpoint(client *endpoint.Client) *SkillsRecentEndpoint {
	return &SkillsRecentEndpoint{client: client}
}

// SkillsRecentEndpointListParams contains optional query parameters for List.
type SkillsRecentEndpointListParams struct {
	// Limit - Number of skills to return, from 1 to 50. Defaults to 10.
	Limit *float64 `json:"limit,omitempty"`
}

// List returns the skills you most recently opened, created, edited or read through MCP, newest first. Requires a member or consumer caller.
func (e *SkillsRecentEndpoint) List(instanceId string, params *SkillsRecentEndpointListParams) (*recent.SkillsRecentListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "skills", "recent"},
		Query: query,
	}
	var result recent.SkillsRecentListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
