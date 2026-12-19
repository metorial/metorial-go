package customproviders

import (
	"encoding/json"
	"time"
)

// AiGatewayCustomProvidersRefreshModelsOutputModelSync - The gateway fetches the provider's model list about every hour, using the credentials of a connection to it.
type AiGatewayCustomProvidersRefreshModelsOutputModelSync struct {
	// Status - `failed` when the last fetch failed, see `error`. `unsupported` when the provider has no model list, so models are added by hand.
	Status string `json:"status"`
	// Error - Why the last fetch failed. Null after a successful fetch.
	Error *string `json:"error,omitempty"`
	// LastSyncedAt - When the model list was last fetched successfully
	LastSyncedAt *time.Time `json:"last_synced_at,omitempty"`
	// NextSyncAt - When the model list is fetched next
	NextSyncAt *time.Time `json:"next_sync_at,omitempty"`
}

// AiGatewayCustomProvidersRefreshModelsOutput represents the ai gateway custom providers refresh models output type.
type AiGatewayCustomProvidersRefreshModelsOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - URL-safe name, unique within the instance. Requests name its models as `<slug>:<model id>`.
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Dialect - The API the provider speaks: OpenAI Chat Completions, OpenAI Responses or Anthropic Messages.
	Dialect string `json:"dialect"`
	// BaseUrl - The URL the API paths are appended to, for example `https://llm.example.com/v1`. Must use https outside on-prem installations.
	BaseUrl string `json:"base_url"`
	// AllowUndeclaredModels - When `true`, requests may name models missing from the provider's model list. Those requests are not priced.
	AllowUndeclaredModels bool `json:"allow_undeclared_models"`
	// ModelCount - How many models the provider currently lists or you added by hand
	ModelCount float64 `json:"model_count"`
	// ModelSync - The gateway fetches the provider's model list about every hour, using the credentials of a connection to it.
	ModelSync AiGatewayCustomProvidersRefreshModelsOutputModelSync `json:"model_sync"`
	// DeletedAt - When this was deleted. `null` while active.
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapAiGatewayCustomProvidersRefreshModelsOutputFromJSON deserializes JSON data into a AiGatewayCustomProvidersRefreshModelsOutput.
func MapAiGatewayCustomProvidersRefreshModelsOutputFromJSON(data []byte) (*AiGatewayCustomProvidersRefreshModelsOutput, error) {
	var v AiGatewayCustomProvidersRefreshModelsOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersRefreshModelsOutputToJSON serializes a AiGatewayCustomProvidersRefreshModelsOutput to JSON.
func MapAiGatewayCustomProvidersRefreshModelsOutputToJSON(v *AiGatewayCustomProvidersRefreshModelsOutput) ([]byte, error) {
	return json.Marshal(v)
}
