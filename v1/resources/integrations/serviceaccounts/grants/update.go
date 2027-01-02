package grants

import (
	"encoding/json"
	"time"
)

// IntegrationsServiceAccountsGrantsUpdateOutputConsumerGroup - Consumer group whose members can use the service account.
type IntegrationsServiceAccountsGrantsUpdateOutputConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// IntegrationsServiceAccountsGrantsUpdateOutputConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
type IntegrationsServiceAccountsGrantsUpdateOutputConsumerProfile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the consumer.
	Email string `json:"email"`
}

// IntegrationsServiceAccountsGrantsUpdateOutput represents the integrations service accounts grants update output type.
type IntegrationsServiceAccountsGrantsUpdateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ServiceAccountId - Service account the grant gives access to.
	ServiceAccountId string `json:"service_account_id"`
	// ConsumerGroup - Consumer group whose members can use the service account.
	ConsumerGroup IntegrationsServiceAccountsGrantsUpdateOutputConsumerGroup `json:"consumer_group"`
	// ConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
	ConsumerProfile *IntegrationsServiceAccountsGrantsUpdateOutputConsumerProfile `json:"consumer_profile,omitempty"`
	// IsDefault - When `true`, the service account is preselected for the group’s members. A consumer with several default service accounts for the same provider gets none preselected.
	IsDefault bool `json:"is_default"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapIntegrationsServiceAccountsGrantsUpdateOutputFromJSON deserializes JSON data into a IntegrationsServiceAccountsGrantsUpdateOutput.
func MapIntegrationsServiceAccountsGrantsUpdateOutputFromJSON(data []byte) (*IntegrationsServiceAccountsGrantsUpdateOutput, error) {
	var v IntegrationsServiceAccountsGrantsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsGrantsUpdateOutputToJSON serializes a IntegrationsServiceAccountsGrantsUpdateOutput to JSON.
func MapIntegrationsServiceAccountsGrantsUpdateOutputToJSON(v *IntegrationsServiceAccountsGrantsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// IntegrationsServiceAccountsGrantsUpdateBody represents the integrations service accounts grants update body type.
type IntegrationsServiceAccountsGrantsUpdateBody struct {
	// IsDefault - When `true`, the service account is preselected for the group’s members. Defaults to `false` on create.
	IsDefault *bool `json:"is_default,omitempty"`
}

// MapIntegrationsServiceAccountsGrantsUpdateBodyFromJSON deserializes JSON data into a IntegrationsServiceAccountsGrantsUpdateBody.
func MapIntegrationsServiceAccountsGrantsUpdateBodyFromJSON(data []byte) (*IntegrationsServiceAccountsGrantsUpdateBody, error) {
	var v IntegrationsServiceAccountsGrantsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsGrantsUpdateBodyToJSON serializes a IntegrationsServiceAccountsGrantsUpdateBody to JSON.
func MapIntegrationsServiceAccountsGrantsUpdateBodyToJSON(v *IntegrationsServiceAccountsGrantsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
