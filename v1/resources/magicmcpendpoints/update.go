package magicmcpendpoints

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// MagicMcpEndpointsUpdateOutputMembersMagicMcpServer - Server the member routes to. `null` unless `type` is `magic_mcp_server`.
type MagicMcpEndpointsUpdateOutputMembersMagicMcpServer struct {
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

// MagicMcpEndpointsUpdateOutputMembersConnectionAccount - Connected account the member routes to. `null` unless `type` is `connection_account`.
type MagicMcpEndpointsUpdateOutputMembersConnectionAccount struct {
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

// MagicMcpEndpointsUpdateOutputMembers represents the magic mcp endpoints update output members type.
type MagicMcpEndpointsUpdateOutputMembers struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Type - What the member routes to. `magic_mcp_server` members route to a magic MCP server, `connection_account` members to one connected account.
	Type string `json:"type"`
	// MagicMcpServer - Server the member routes to. `null` unless `type` is `magic_mcp_server`.
	MagicMcpServer *MagicMcpEndpointsUpdateOutputMembersMagicMcpServer `json:"magic_mcp_server,omitempty"`
	// ConnectionAccount - Connected account the member routes to. `null` unless `type` is `connection_account`.
	ConnectionAccount *MagicMcpEndpointsUpdateOutputMembersConnectionAccount `json:"connection_account,omitempty"`
	// ToolFilters - Limits which of the member's tools the endpoint exposes. `null` exposes all of them.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// MagicMcpEndpointsUpdateOutputSkillSelection represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type MagicMcpEndpointsUpdateOutputSkillSelection struct {
	// Type - Only the listed skills and the skills in the listed groups are exposed.
	Type *string `json:"type,omitempty"`
	// SkillIds - IDs of the selected skills.
	SkillIds *[]string `json:"skill_ids,omitempty"`
	// SkillGroupIds - IDs of the selected skill groups.
	SkillGroupIds *[]string `json:"skill_group_ids,omitempty"`
}

// MagicMcpEndpointsUpdateOutputAccessOwnerOrganizationMember - Organization member associated with this owner.
type MagicMcpEndpointsUpdateOutputAccessOwnerOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// MagicMcpEndpointsUpdateOutputAccessOwnerConsumer - Consumer and profile associated with this owner.
type MagicMcpEndpointsUpdateOutputAccessOwnerConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// MagicMcpEndpointsUpdateOutputAccessOwner - The actor that owns this resource, if any.
type MagicMcpEndpointsUpdateOutputAccessOwner struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *MagicMcpEndpointsUpdateOutputAccessOwnerOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *MagicMcpEndpointsUpdateOutputAccessOwnerConsumer `json:"consumer,omitempty"`
}

// MagicMcpEndpointsUpdateOutputAccess - Resource ownership and access settings.
type MagicMcpEndpointsUpdateOutputAccess struct {
	// Source - Integration resource source, or null when the resource is not from Explorer.
	Source *string `json:"source,omitempty"`
	// Type - Whether usage is public or locked to the owner under the project ownership rules.
	Type string `json:"type"`
	// Visibility - Whether visibility is unrestricted or limited to the owner under the project ownership rules.
	Visibility string `json:"visibility"`
	// Owner - The actor that owns this resource, if any.
	Owner *MagicMcpEndpointsUpdateOutputAccessOwner `json:"owner,omitempty"`
}

// MagicMcpEndpointsUpdateOutput represents the magic mcp endpoints update output type.
type MagicMcpEndpointsUpdateOutput struct {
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
	Members []MagicMcpEndpointsUpdateOutputMembers `json:"members"`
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
	SkillSelection MagicMcpEndpointsUpdateOutputSkillSelection `json:"skill_selection"`
	// Access - Resource ownership and access settings.
	Access MagicMcpEndpointsUpdateOutputAccess `json:"access"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapMagicMcpEndpointsUpdateOutputFromJSON deserializes JSON data into a MagicMcpEndpointsUpdateOutput.
func MapMagicMcpEndpointsUpdateOutputFromJSON(data []byte) (*MagicMcpEndpointsUpdateOutput, error) {
	var v MagicMcpEndpointsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapMagicMcpEndpointsUpdateOutputToJSON serializes a MagicMcpEndpointsUpdateOutput to JSON.
func MapMagicMcpEndpointsUpdateOutputToJSON(v *MagicMcpEndpointsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// MagicMcpEndpointsUpdateBodySkillSelection represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type MagicMcpEndpointsUpdateBodySkillSelection struct {
	// Type - Expose only the listed skills and the skills in the listed groups.
	Type *string `json:"type,omitempty"`
	// SkillIds - IDs of the skills to expose.
	SkillIds *[]string `json:"skill_ids,omitempty"`
	// SkillGroupIds - IDs of the skill groups to expose. Membership is resolved on every request.
	SkillGroupIds *[]string `json:"skill_group_ids,omitempty"`
}

// MagicMcpEndpointsUpdateBodyMembers represents the magic mcp endpoints update body members type.
type MagicMcpEndpointsUpdateBodyMembers struct {
	// Type - Routes to a magic MCP server.
	Type string `json:"type"`
	// MagicMcpServerId - Server to route to.
	MagicMcpServerId string `json:"magic_mcp_server_id"`
	// ToolFilters - Limits which tools the provider can call. Omitted allows all tools.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// MagicMcpEndpointsUpdateBody represents the magic mcp endpoints update body type.
type MagicMcpEndpointsUpdateBody struct {
	// Name - Display name. `null` clears it.
	Name *nullable.Nullable[string] `json:"name,omitempty"`
	// Description - Free-text description. `null` clears it.
	Description *nullable.Nullable[string] `json:"description,omitempty"`
	// Metadata - Custom data to identify or organize the endpoint. Replaces existing metadata.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// EnableSkillEditing - Expose skill editing tools on this endpoint so the connecting consumer can read and edit the skills they have access to. Only connections authenticated with a magic MCP token bound to a single consumer get the tools; connections using a publishable key do not. Requires skills to be enabled for the instance and consumer skill editing to be allowed for the project. The tools disappear if either is turned off later.
	EnableSkillEditing *bool `json:"enable_skill_editing,omitempty"`
	// EnableSkillResources - Serve skills on this endpoint over MCP (the skills extension: skill:// resources, skills/list and skills/get) so the connecting consumer can read the skills they have access to. Only connections authenticated with a magic MCP token bound to a single consumer get the skills. Requires skills to be enabled for the instance.
	EnableSkillResources *bool `json:"enable_skill_resources,omitempty"`
	// SkillSelection - Which skills the endpoint exposes, both as skill resources and through the skill editing tools. Defaults to all skills the consumer has access to. A `selected` selection on a consumer-owned endpoint requires the project to allow skill selection.
	SkillSelection *MagicMcpEndpointsUpdateBodySkillSelection `json:"skill_selection,omitempty"`
	// Members - What the endpoint routes to. Replaces all current members. Omit to keep the current members.
	Members *[]MagicMcpEndpointsUpdateBodyMembers `json:"members,omitempty"`
}

// MapMagicMcpEndpointsUpdateBodyFromJSON deserializes JSON data into a MagicMcpEndpointsUpdateBody.
func MapMagicMcpEndpointsUpdateBodyFromJSON(data []byte) (*MagicMcpEndpointsUpdateBody, error) {
	var v MagicMcpEndpointsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapMagicMcpEndpointsUpdateBodyToJSON serializes a MagicMcpEndpointsUpdateBody to JSON.
func MapMagicMcpEndpointsUpdateBodyToJSON(v *MagicMcpEndpointsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
