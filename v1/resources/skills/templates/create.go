package templates

import (
	"encoding/json"
	"time"
)

// SkillsTemplatesCreateOutputItemsIntegrationConfiguration - Which settings integration instances may customize.
type SkillsTemplatesCreateOutputItemsIntegrationConfiguration struct {
	// CanAttachCustomToolFilters - Lets integration instances attach their own tool filters.
	CanAttachCustomToolFilters bool `json:"can_attach_custom_tool_filters"`
	// CanAttachCustomProviderConfig - Lets integration instances use their own provider configs.
	CanAttachCustomProviderConfig bool `json:"can_attach_custom_provider_config"`
	// CanOverrideToolFilters - Lets integration instances ignore the integration tool filters.
	CanOverrideToolFilters bool `json:"can_override_tool_filters"`
	// EnableCallbackTools - Reserved for callback event tools, which are currently unavailable. Has no effect.
	EnableCallbackTools bool `json:"enable_callback_tools"`
	// UseIntegrationNameInToolNames - Names session providers after the integration instead of the provider. `null` uses the default.
	UseIntegrationNameInToolNames *bool `json:"use_integration_name_in_tool_names,omitempty"`
}

// SkillsTemplatesCreateOutputItemsIntegration represents the skills templates create output items integration type.
type SkillsTemplatesCreateOutputItemsIntegration struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - URL-safe name, unique across Metorial.
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// Configuration - Which settings integration instances may customize.
	Configuration SkillsTemplatesCreateOutputItemsIntegrationConfiguration `json:"configuration"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// SkillsTemplatesCreateOutputItemsProvider represents the skills templates create output items provider type.
type SkillsTemplatesCreateOutputItemsProvider struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Slug - URL-safe name for the provider.
	Slug string `json:"slug"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// SkillsTemplatesCreateOutputItems represents the skills templates create output items type.
type SkillsTemplatesCreateOutputItems struct {
	Object      string                                       `json:"object"`
	Id          string                                       `json:"id"`
	Type        string                                       `json:"type"`
	Integration *SkillsTemplatesCreateOutputItemsIntegration `json:"integration,omitempty"`
	Provider    *SkillsTemplatesCreateOutputItemsProvider    `json:"provider,omitempty"`
	CreatedAt   time.Time                                    `json:"created_at"`
	UpdatedAt   time.Time                                    `json:"updated_at"`
}

// SkillsTemplatesCreateOutput represents the skills templates create output type.
type SkillsTemplatesCreateOutput struct {
	Object      string                             `json:"object"`
	Id          string                             `json:"id"`
	Status      string                             `json:"status"`
	Owner       string                             `json:"owner"`
	Slug        string                             `json:"slug"`
	Name        string                             `json:"name"`
	Description *string                            `json:"description,omitempty"`
	Metadata    map[string]any                     `json:"metadata"`
	StoreId     string                             `json:"store_id"`
	Items       []SkillsTemplatesCreateOutputItems `json:"items"`
	CreatedAt   time.Time                          `json:"created_at"`
	UpdatedAt   time.Time                          `json:"updated_at"`
}

// MapSkillsTemplatesCreateOutputFromJSON deserializes JSON data into a SkillsTemplatesCreateOutput.
func MapSkillsTemplatesCreateOutputFromJSON(data []byte) (*SkillsTemplatesCreateOutput, error) {
	var v SkillsTemplatesCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapSkillsTemplatesCreateOutputToJSON serializes a SkillsTemplatesCreateOutput to JSON.
func MapSkillsTemplatesCreateOutputToJSON(v *SkillsTemplatesCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// SkillsTemplatesCreateBody represents the skills templates create body type.
type SkillsTemplatesCreateBody struct {
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data to identify or organize the skill template.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// FromSkillId - Skill to copy content and items from, by ID.
	FromSkillId *string `json:"from_skill_Id,omitempty"`
}

// MapSkillsTemplatesCreateBodyFromJSON deserializes JSON data into a SkillsTemplatesCreateBody.
func MapSkillsTemplatesCreateBodyFromJSON(data []byte) (*SkillsTemplatesCreateBody, error) {
	var v SkillsTemplatesCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapSkillsTemplatesCreateBodyToJSON serializes a SkillsTemplatesCreateBody to JSON.
func MapSkillsTemplatesCreateBodyToJSON(v *SkillsTemplatesCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
