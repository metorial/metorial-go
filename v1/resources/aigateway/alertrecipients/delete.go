package alertrecipients

import (
	"encoding/json"
	"time"
)

// AiGatewayAlertRecipientsDeleteOutputMember - Member who receives the alert. `null` when the member is no longer active in the organization.
type AiGatewayAlertRecipientsDeleteOutputMember struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the member.
	Email string `json:"email"`
	// Role - Role of the member in the organization. It does not affect whether the member can receive alerts.
	Role string `json:"role"`
}

// AiGatewayAlertRecipientsDeleteOutput represents the ai gateway alert recipients delete output type.
type AiGatewayAlertRecipientsDeleteOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// LimitAlertId - Alert the member receives. `null` when the member receives every alert of the instance.
	LimitAlertId *string `json:"limit_alert_id,omitempty"`
	// Member - Member who receives the alert. `null` when the member is no longer active in the organization.
	Member *AiGatewayAlertRecipientsDeleteOutputMember `json:"member,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapAiGatewayAlertRecipientsDeleteOutputFromJSON deserializes JSON data into a AiGatewayAlertRecipientsDeleteOutput.
func MapAiGatewayAlertRecipientsDeleteOutputFromJSON(data []byte) (*AiGatewayAlertRecipientsDeleteOutput, error) {
	var v AiGatewayAlertRecipientsDeleteOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayAlertRecipientsDeleteOutputToJSON serializes a AiGatewayAlertRecipientsDeleteOutput to JSON.
func MapAiGatewayAlertRecipientsDeleteOutputToJSON(v *AiGatewayAlertRecipientsDeleteOutput) ([]byte, error) {
	return json.Marshal(v)
}
