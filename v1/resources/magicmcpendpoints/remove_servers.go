package magicmcpendpoints

import (
	"encoding/json"
	"time"
)

// MagicMcpEndpointsRemoveServersOutputMembersMagicMcpServer - Server the member routes to. `null` unless `type` is `magic_mcp_server`.
type MagicMcpEndpointsRemoveServersOutputMembersMagicMcpServer struct {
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

// MagicMcpEndpointsRemoveServersOutputMembersConnectionAccount - Connected account the member routes to. `null` unless `type` is `connection_account`.
type MagicMcpEndpointsRemoveServersOutputMembersConnectionAccount struct {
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

// MagicMcpEndpointsRemoveServersOutputMembers represents the magic mcp endpoints remove servers output members type.
type MagicMcpEndpointsRemoveServersOutputMembers struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Type - What the member routes to. `magic_mcp_server` members route to a magic MCP server, `connection_account` members to one connected account.
	Type string `json:"type"`
	// MagicMcpServer - Server the member routes to. `null` unless `type` is `magic_mcp_server`.
	MagicMcpServer *MagicMcpEndpointsRemoveServersOutputMembersMagicMcpServer `json:"magic_mcp_server,omitempty"`
	// ConnectionAccount - Connected account the member routes to. `null` unless `type` is `connection_account`.
	ConnectionAccount *MagicMcpEndpointsRemoveServersOutputMembersConnectionAccount `json:"connection_account,omitempty"`
	// ToolFilters - Limits which of the member's tools the endpoint exposes. `null` exposes all of them.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// MagicMcpEndpointsRemoveServersOutputSkillSelection represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type MagicMcpEndpointsRemoveServersOutputSkillSelection struct {
	// Type - Only the listed skills and the skills in the listed groups are exposed.
	Type *string `json:"type,omitempty"`
	// SkillIds - IDs of the selected skills.
	SkillIds *[]string `json:"skill_ids,omitempty"`
	// SkillGroupIds - IDs of the selected skill groups.
	SkillGroupIds *[]string `json:"skill_group_ids,omitempty"`
}

// MagicMcpEndpointsRemoveServersOutputAccessOwnerOrganizationMember - Organization member associated with this owner.
type MagicMcpEndpointsRemoveServersOutputAccessOwnerOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// MagicMcpEndpointsRemoveServersOutputAccessOwnerConsumer - Consumer and profile associated with this owner.
type MagicMcpEndpointsRemoveServersOutputAccessOwnerConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// MagicMcpEndpointsRemoveServersOutputAccessOwner - The actor that owns this resource, if any.
type MagicMcpEndpointsRemoveServersOutputAccessOwner struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *MagicMcpEndpointsRemoveServersOutputAccessOwnerOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *MagicMcpEndpointsRemoveServersOutputAccessOwnerConsumer `json:"consumer,omitempty"`
}

// MagicMcpEndpointsRemoveServersOutputAccess - Resource ownership and access settings.
type MagicMcpEndpointsRemoveServersOutputAccess struct {
	// Source - Integration resource source, or null when the resource is not from Explorer.
	Source *string `json:"source,omitempty"`
	// Type - Whether usage is public or locked to the owner under the project ownership rules.
	Type string `json:"type"`
	// Visibility - Whether visibility is unrestricted or limited to the owner under the project ownership rules.
	Visibility string `json:"visibility"`
	// Owner - The actor that owns this resource, if any.
	Owner *MagicMcpEndpointsRemoveServersOutputAccessOwner `json:"owner,omitempty"`
}

// MagicMcpEndpointsRemoveServersOutput represents the magic mcp endpoints remove servers output type.
type MagicMcpEndpointsRemoveServersOutput struct {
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
	Members []MagicMcpEndpointsRemoveServersOutputMembers `json:"members"`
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
	SkillSelection MagicMcpEndpointsRemoveServersOutputSkillSelection `json:"skill_selection"`
	// Access - Resource ownership and access settings.
	Access MagicMcpEndpointsRemoveServersOutputAccess `json:"access"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapMagicMcpEndpointsRemoveServersOutputFromJSON deserializes JSON data into a MagicMcpEndpointsRemoveServersOutput.
func MapMagicMcpEndpointsRemoveServersOutputFromJSON(data []byte) (*MagicMcpEndpointsRemoveServersOutput, error) {
	var v MagicMcpEndpointsRemoveServersOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapMagicMcpEndpointsRemoveServersOutputToJSON serializes a MagicMcpEndpointsRemoveServersOutput to JSON.
func MapMagicMcpEndpointsRemoveServersOutputToJSON(v *MagicMcpEndpointsRemoveServersOutput) ([]byte, error) {
	return json.Marshal(v)
}

// MagicMcpEndpointsRemoveServersBody represents the magic mcp endpoints remove servers body type.
type MagicMcpEndpointsRemoveServersBody struct {
	// MagicMcpServerIds - Servers to remove from the endpoint.
	MagicMcpServerIds []string `json:"magic_mcp_server_ids"`
}

// MapMagicMcpEndpointsRemoveServersBodyFromJSON deserializes JSON data into a MagicMcpEndpointsRemoveServersBody.
func MapMagicMcpEndpointsRemoveServersBodyFromJSON(data []byte) (*MagicMcpEndpointsRemoveServersBody, error) {
	var v MagicMcpEndpointsRemoveServersBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapMagicMcpEndpointsRemoveServersBodyToJSON serializes a MagicMcpEndpointsRemoveServersBody to JSON.
func MapMagicMcpEndpointsRemoveServersBodyToJSON(v *MagicMcpEndpointsRemoveServersBody) ([]byte, error) {
	return json.Marshal(v)
}
