package providergroups

import (
	"encoding/json"
	"time"
)

// ProviderGroupsDeleteOutput represents the provider groups delete output type.
type ProviderGroupsDeleteOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Slug - URL-safe name for the group.
	Slug string `json:"slug"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapProviderGroupsDeleteOutputFromJSON deserializes JSON data into a ProviderGroupsDeleteOutput.
func MapProviderGroupsDeleteOutputFromJSON(data []byte) (*ProviderGroupsDeleteOutput, error) {
	var v ProviderGroupsDeleteOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderGroupsDeleteOutputToJSON serializes a ProviderGroupsDeleteOutput to JSON.
func MapProviderGroupsDeleteOutputToJSON(v *ProviderGroupsDeleteOutput) ([]byte, error) {
	return json.Marshal(v)
}
