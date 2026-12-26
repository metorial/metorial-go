package grants

import (
	"encoding/json"
	"time"
)

// IntegrationsServiceAccountsGrantsCreateOutputConsumerGroup - Consumer group whose members can use the service account.
type IntegrationsServiceAccountsGrantsCreateOutputConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// IntegrationsServiceAccountsGrantsCreateOutputConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
type IntegrationsServiceAccountsGrantsCreateOutputConsumerProfile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the consumer.
	Email string `json:"email"`
}

// IntegrationsServiceAccountsGrantsCreateOutput represents the integrations service accounts grants create output type.
type IntegrationsServiceAccountsGrantsCreateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ServiceAccountId - Service account the grant gives access to.
	ServiceAccountId string `json:"service_account_id"`
	// ConsumerGroup - Consumer group whose members can use the service account.
	ConsumerGroup IntegrationsServiceAccountsGrantsCreateOutputConsumerGroup `json:"consumer_group"`
	// ConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
	ConsumerProfile *IntegrationsServiceAccountsGrantsCreateOutputConsumerProfile `json:"consumer_profile,omitempty"`
	// IsDefault - When `true`, the service account is preselected for the group’s members. A consumer with several default service accounts for the same provider gets none preselected.
	IsDefault bool `json:"is_default"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapIntegrationsServiceAccountsGrantsCreateOutputFromJSON deserializes JSON data into a IntegrationsServiceAccountsGrantsCreateOutput.
func MapIntegrationsServiceAccountsGrantsCreateOutputFromJSON(data []byte) (*IntegrationsServiceAccountsGrantsCreateOutput, error) {
	var v IntegrationsServiceAccountsGrantsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsGrantsCreateOutputToJSON serializes a IntegrationsServiceAccountsGrantsCreateOutput to JSON.
func MapIntegrationsServiceAccountsGrantsCreateOutputToJSON(v *IntegrationsServiceAccountsGrantsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// IntegrationsServiceAccountsGrantsCreateBody represents the integrations service accounts grants create body type.
type IntegrationsServiceAccountsGrantsCreateBody struct {
	// ConsumerGroupId - Consumer group to grant. Pass this or `consumer_profile_id`.
	ConsumerGroupId *string `json:"consumer_group_id,omitempty"`
	// ConsumerProfileId - Consumer to grant. Pass this or `consumer_group_id`.
	ConsumerProfileId *string `json:"consumer_profile_id,omitempty"`
	// IsDefault - When `true`, the service account is preselected for the group’s members. Defaults to `false` on create.
	IsDefault *bool `json:"is_default,omitempty"`
}

// MapIntegrationsServiceAccountsGrantsCreateBodyFromJSON deserializes JSON data into a IntegrationsServiceAccountsGrantsCreateBody.
func MapIntegrationsServiceAccountsGrantsCreateBodyFromJSON(data []byte) (*IntegrationsServiceAccountsGrantsCreateBody, error) {
	var v IntegrationsServiceAccountsGrantsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsGrantsCreateBodyToJSON serializes a IntegrationsServiceAccountsGrantsCreateBody to JSON.
func MapIntegrationsServiceAccountsGrantsCreateBodyToJSON(v *IntegrationsServiceAccountsGrantsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
