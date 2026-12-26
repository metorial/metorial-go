package grants

import (
	"encoding/json"
	"time"
)

// IntegrationsServiceAccountsGrantsDeleteOutputConsumerGroup - Consumer group whose members can use the service account.
type IntegrationsServiceAccountsGrantsDeleteOutputConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// IntegrationsServiceAccountsGrantsDeleteOutputConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
type IntegrationsServiceAccountsGrantsDeleteOutputConsumerProfile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the consumer.
	Email string `json:"email"`
}

// IntegrationsServiceAccountsGrantsDeleteOutput represents the integrations service accounts grants delete output type.
type IntegrationsServiceAccountsGrantsDeleteOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ServiceAccountId - Service account the grant gives access to.
	ServiceAccountId string `json:"service_account_id"`
	// ConsumerGroup - Consumer group whose members can use the service account.
	ConsumerGroup IntegrationsServiceAccountsGrantsDeleteOutputConsumerGroup `json:"consumer_group"`
	// ConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
	ConsumerProfile *IntegrationsServiceAccountsGrantsDeleteOutputConsumerProfile `json:"consumer_profile,omitempty"`
	// IsDefault - When `true`, the service account is preselected for the group’s members. A consumer with several default service accounts for the same provider gets none preselected.
	IsDefault bool `json:"is_default"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapIntegrationsServiceAccountsGrantsDeleteOutputFromJSON deserializes JSON data into a IntegrationsServiceAccountsGrantsDeleteOutput.
func MapIntegrationsServiceAccountsGrantsDeleteOutputFromJSON(data []byte) (*IntegrationsServiceAccountsGrantsDeleteOutput, error) {
	var v IntegrationsServiceAccountsGrantsDeleteOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsGrantsDeleteOutputToJSON serializes a IntegrationsServiceAccountsGrantsDeleteOutput to JSON.
func MapIntegrationsServiceAccountsGrantsDeleteOutputToJSON(v *IntegrationsServiceAccountsGrantsDeleteOutput) ([]byte, error) {
	return json.Marshal(v)
}
