package magicmcpendpoints

import (
	"encoding/json"
	"time"
)

// MagicMcpEndpointsAddMembersOutputMembersMagicMcpServer - Server the member routes to. `null` unless `type` is `magic_mcp_server`.
type MagicMcpEndpointsAddMembersOutputMembersMagicMcpServer struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `disabled` while the project doesn’t allow portal users to create their own servers. `archived` once the server is deleted.
	Status string `json:"status"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
}

// MagicMcpEndpointsAddMembersOutputMembersConnectionAccount - Connected account the member routes to. `null` unless `type` is `connection_account`.
type MagicMcpEndpointsAddMembersOutputMembersConnectionAccount struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Type - `personal` accounts were connected by the consumer. `service_account` accounts are shared credentials an admin set up for the connector.
	Type string `json:"type"`
	// Status - `needs_reauth` when the credentials stopped working. Tools of the account fail until the consumer reconnects it.
	Status string `json:"status"`
	// Label - Name to show for the account. `null` when neither the consumer nor the connected service named it.
	Label *string `json:"label,omitempty"`
}

// MagicMcpEndpointsAddMembersOutputMembers represents the magic mcp endpoints add members output members type.
type MagicMcpEndpointsAddMembersOutputMembers struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Type - What the member routes to. `magic_mcp_server` members route to a magic MCP server, `connection_account` members to one connected account.
	Type string `json:"type"`
	// MagicMcpServer - Server the member routes to. `null` unless `type` is `magic_mcp_server`.
	MagicMcpServer *MagicMcpEndpointsAddMembersOutputMembersMagicMcpServer `json:"magic_mcp_server,omitempty"`
	// ConnectionAccount - Connected account the member routes to. `null` unless `type` is `connection_account`.
	ConnectionAccount *MagicMcpEndpointsAddMembersOutputMembersConnectionAccount `json:"connection_account,omitempty"`
	// ToolFilters - Limits which of the member's tools the endpoint exposes. `null` exposes all of them.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// MagicMcpEndpointsAddMembersOutputSkillSelection represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type MagicMcpEndpointsAddMembersOutputSkillSelection struct {
	// Type - Only the listed skills and the skills in the listed groups are exposed.
	Type *string `json:"type,omitempty"`
	// SkillIds - IDs of the selected skills.
	SkillIds *[]string `json:"skill_ids,omitempty"`
	// SkillGroupIds - IDs of the selected skill groups.
	SkillGroupIds *[]string `json:"skill_group_ids,omitempty"`
}

// MagicMcpEndpointsAddMembersOutputAccessOwnerOrganizationMember - Organization member associated with this owner.
type MagicMcpEndpointsAddMembersOutputAccessOwnerOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// MagicMcpEndpointsAddMembersOutputAccessOwnerConsumer - Consumer and profile associated with this owner.
type MagicMcpEndpointsAddMembersOutputAccessOwnerConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// MagicMcpEndpointsAddMembersOutputAccessOwner - The actor that owns this resource, if any.
type MagicMcpEndpointsAddMembersOutputAccessOwner struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *MagicMcpEndpointsAddMembersOutputAccessOwnerOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *MagicMcpEndpointsAddMembersOutputAccessOwnerConsumer `json:"consumer,omitempty"`
}

// MagicMcpEndpointsAddMembersOutputAccess - Resource ownership and access settings.
type MagicMcpEndpointsAddMembersOutputAccess struct {
	// Source - Integration resource source, or null when the resource is not from Explorer.
	Source *string `json:"source,omitempty"`
	// Type - Whether usage is public or locked to the owner under the project ownership rules.
	Type string `json:"type"`
	// Visibility - Whether visibility is unrestricted or limited to the owner under the project ownership rules.
	Visibility string `json:"visibility"`
	// Owner - The actor that owns this resource, if any.
	Owner *MagicMcpEndpointsAddMembersOutputAccessOwner `json:"owner,omitempty"`
}

// MagicMcpEndpointsAddMembersOutput represents the magic mcp endpoints add members output type.
type MagicMcpEndpointsAddMembersOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you delete the endpoint. Archived endpoints stay listable.
	Status string `json:"status"`
	// Slug - URL-safe name, unique within the instance.
	Slug string `json:"slug"`
	// Url - Connection URL for the endpoint.
	Url string `json:"url"`
	// Members - What the endpoint routes to, in the order they were added.
	Members []MagicMcpEndpointsAddMembersOutputMembers `json:"members"`
	// Servers - Servers the endpoint routes to. The `magic_mcp_server` entries of `members`.
	Servers []map[string]any `json:"servers"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata map[string]any `json:"metadata"`
	// EnableSkillEditing - Whether consumers connecting through this endpoint with a consumer magic MCP token get tools to read and edit the skills they have access to. The tools are hidden while skills are disabled for the instance.
	EnableSkillEditing bool `json:"enable_skill_editing"`
	// EnableSkillResources - Whether consumers connecting through this endpoint with a consumer magic MCP token can read the skills they have access to over MCP, as skill:// resources with skills/list and skills/get. Skills are hidden while skills are disabled for the instance.
	EnableSkillResources bool `json:"enable_skill_resources"`
	// SkillSelection - Which skills the endpoint exposes, both as skill resources and through the skill editing tools.
	SkillSelection MagicMcpEndpointsAddMembersOutputSkillSelection `json:"skill_selection"`
	// Access - Resource ownership and access settings.
	Access MagicMcpEndpointsAddMembersOutputAccess `json:"access"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapMagicMcpEndpointsAddMembersOutputFromJSON deserializes JSON data into a MagicMcpEndpointsAddMembersOutput.
func MapMagicMcpEndpointsAddMembersOutputFromJSON(data []byte) (*MagicMcpEndpointsAddMembersOutput, error) {
	var v MagicMcpEndpointsAddMembersOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapMagicMcpEndpointsAddMembersOutputToJSON serializes a MagicMcpEndpointsAddMembersOutput to JSON.
func MapMagicMcpEndpointsAddMembersOutputToJSON(v *MagicMcpEndpointsAddMembersOutput) ([]byte, error) {
	return json.Marshal(v)
}

// MagicMcpEndpointsAddMembersBodyMembers represents the magic mcp endpoints add members body members type.
type MagicMcpEndpointsAddMembersBodyMembers struct {
	// Type - Routes to a magic MCP server.
	Type string `json:"type"`
	// MagicMcpServerId - Server to route to.
	MagicMcpServerId string `json:"magic_mcp_server_id"`
	// ToolFilters - Limits which tools the provider can call. Omitted allows all tools.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// MagicMcpEndpointsAddMembersBody represents the magic mcp endpoints add members body type.
type MagicMcpEndpointsAddMembersBody struct {
	// Members - Members to add to the endpoint.
	Members []MagicMcpEndpointsAddMembersBodyMembers `json:"members"`
}

// MapMagicMcpEndpointsAddMembersBodyFromJSON deserializes JSON data into a MagicMcpEndpointsAddMembersBody.
func MapMagicMcpEndpointsAddMembersBodyFromJSON(data []byte) (*MagicMcpEndpointsAddMembersBody, error) {
	var v MagicMcpEndpointsAddMembersBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapMagicMcpEndpointsAddMembersBodyToJSON serializes a MagicMcpEndpointsAddMembersBody to JSON.
func MapMagicMcpEndpointsAddMembersBodyToJSON(v *MagicMcpEndpointsAddMembersBody) ([]byte, error) {
	return json.Marshal(v)
}
