package alertrecipients

import (
	"encoding/json"
	"time"
)

// AiGatewayAlertRecipientsCreateOutputMember - Member who receives the alert. `null` when the member is no longer active in the organization.
type AiGatewayAlertRecipientsCreateOutputMember struct {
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

// AiGatewayAlertRecipientsCreateOutput represents the ai gateway alert recipients create output type.
type AiGatewayAlertRecipientsCreateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// LimitAlertId - Alert the member receives. `null` when the member receives every alert of the instance.
	LimitAlertId *string `json:"limit_alert_id,omitempty"`
	// Member - Member who receives the alert. `null` when the member is no longer active in the organization.
	Member *AiGatewayAlertRecipientsCreateOutputMember `json:"member,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapAiGatewayAlertRecipientsCreateOutputFromJSON deserializes JSON data into a AiGatewayAlertRecipientsCreateOutput.
func MapAiGatewayAlertRecipientsCreateOutputFromJSON(data []byte) (*AiGatewayAlertRecipientsCreateOutput, error) {
	var v AiGatewayAlertRecipientsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayAlertRecipientsCreateOutputToJSON serializes a AiGatewayAlertRecipientsCreateOutput to JSON.
func MapAiGatewayAlertRecipientsCreateOutputToJSON(v *AiGatewayAlertRecipientsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayAlertRecipientsCreateBody represents the ai gateway alert recipients create body type.
type AiGatewayAlertRecipientsCreateBody struct {
	// MemberId - Organization member to notify. Any active member can be a recipient.
	MemberId string `json:"member_id"`
	// LimitAlertId - Limit alert the member receives. Omit to subscribe the member to every alert of the instance, including alerts created later.
	LimitAlertId *string `json:"limit_alert_id,omitempty"`
}

// MapAiGatewayAlertRecipientsCreateBodyFromJSON deserializes JSON data into a AiGatewayAlertRecipientsCreateBody.
func MapAiGatewayAlertRecipientsCreateBodyFromJSON(data []byte) (*AiGatewayAlertRecipientsCreateBody, error) {
	var v AiGatewayAlertRecipientsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayAlertRecipientsCreateBodyToJSON serializes a AiGatewayAlertRecipientsCreateBody to JSON.
func MapAiGatewayAlertRecipientsCreateBodyToJSON(v *AiGatewayAlertRecipientsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
