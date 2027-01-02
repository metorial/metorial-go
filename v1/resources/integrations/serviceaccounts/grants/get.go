package grants

import (
	"encoding/json"
	"time"
)

// IntegrationsServiceAccountsGrantsGetOutputConsumerGroup - Consumer group whose members can use the service account.
type IntegrationsServiceAccountsGrantsGetOutputConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// IntegrationsServiceAccountsGrantsGetOutputConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
type IntegrationsServiceAccountsGrantsGetOutputConsumerProfile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the consumer.
	Email string `json:"email"`
}

// IntegrationsServiceAccountsGrantsGetOutput represents the integrations service accounts grants get output type.
type IntegrationsServiceAccountsGrantsGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ServiceAccountId - Service account the grant gives access to.
	ServiceAccountId string `json:"service_account_id"`
	// ConsumerGroup - Consumer group whose members can use the service account.
	ConsumerGroup IntegrationsServiceAccountsGrantsGetOutputConsumerGroup `json:"consumer_group"`
	// ConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
	ConsumerProfile *IntegrationsServiceAccountsGrantsGetOutputConsumerProfile `json:"consumer_profile,omitempty"`
	// IsDefault - When `true`, the service account is preselected for the group’s members. A consumer with several default service accounts for the same provider gets none preselected.
	IsDefault bool `json:"is_default"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapIntegrationsServiceAccountsGrantsGetOutputFromJSON deserializes JSON data into a IntegrationsServiceAccountsGrantsGetOutput.
func MapIntegrationsServiceAccountsGrantsGetOutputFromJSON(data []byte) (*IntegrationsServiceAccountsGrantsGetOutput, error) {
	var v IntegrationsServiceAccountsGrantsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsGrantsGetOutputToJSON serializes a IntegrationsServiceAccountsGrantsGetOutput to JSON.
func MapIntegrationsServiceAccountsGrantsGetOutputToJSON(v *IntegrationsServiceAccountsGrantsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
