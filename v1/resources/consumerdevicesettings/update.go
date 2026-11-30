package consumerdevicesettings

import (
	"encoding/json"
	"time"
)

// ConsumerDeviceSettingsUpdateOutput represents the consumer device settings update output type.
type ConsumerDeviceSettingsUpdateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// InstanceId - Instance these settings apply to.
	InstanceId string `json:"instance_id"`
	// AiToolDetectionEnabled - When `true`, Metorial Desktop looks for AI tools on enrolled devices and reports what it finds. Off by default.
	AiToolDetectionEnabled bool `json:"ai_tool_detection_enabled"`
	// ConnectionMode - How AI tools connect to integrations Metorial Desktop installs. `local_proxy` (default) keeps secrets out of their config files; `direct` writes them there. Applies to new installs only.
	ConnectionMode string `json:"connection_mode"`
	// PrivacyNoticeAcceptedAt - When an admin accepted the privacy notice for AI tool detection. `null` until accepted; detection can only be turned on after that. The notice governs what detection collects per person: detections name the consumer and email address of each device, even where agent usage hides individuals.
	PrivacyNoticeAcceptedAt *time.Time `json:"privacy_notice_accepted_at,omitempty"`
	// UpdatedAt - Last update time. `null` while the settings were never changed.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// MapConsumerDeviceSettingsUpdateOutputFromJSON deserializes JSON data into a ConsumerDeviceSettingsUpdateOutput.
func MapConsumerDeviceSettingsUpdateOutputFromJSON(data []byte) (*ConsumerDeviceSettingsUpdateOutput, error) {
	var v ConsumerDeviceSettingsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConsumerDeviceSettingsUpdateOutputToJSON serializes a ConsumerDeviceSettingsUpdateOutput to JSON.
func MapConsumerDeviceSettingsUpdateOutputToJSON(v *ConsumerDeviceSettingsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConsumerDeviceSettingsUpdateBody represents the consumer device settings update body type.
type ConsumerDeviceSettingsUpdateBody struct {
	// AiToolDetectionEnabled - When `true`, Metorial Desktop looks for AI tools on enrolled devices and reports them. Fails with 412 until the privacy notice is accepted. Only a user signed in to the dashboard can set `true`; API keys get 403. Refused with 403 while the organization has no AI tool detection.
	AiToolDetectionEnabled *bool `json:"ai_tool_detection_enabled,omitempty"`
	// PrivacyNoticeAccepted - `true` records that you accepted the privacy notice for AI tool detection; accepting again keeps the first acceptance time. Only a user signed in to the dashboard can accept; API keys get 403. `false` withdraws it, which requires detection to be off. Refused with 403 while the organization has no AI tool detection.
	PrivacyNoticeAccepted *bool `json:"privacy_notice_accepted,omitempty"`
	// ConnectionMode - How AI tools connect to integrations Metorial Desktop installs from now on. `local_proxy` keeps secrets out of their config files; `direct` writes them there. Only dashboard users can set `direct`.
	ConnectionMode *string `json:"connection_mode,omitempty"`
}

// MapConsumerDeviceSettingsUpdateBodyFromJSON deserializes JSON data into a ConsumerDeviceSettingsUpdateBody.
func MapConsumerDeviceSettingsUpdateBodyFromJSON(data []byte) (*ConsumerDeviceSettingsUpdateBody, error) {
	var v ConsumerDeviceSettingsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConsumerDeviceSettingsUpdateBodyToJSON serializes a ConsumerDeviceSettingsUpdateBody to JSON.
func MapConsumerDeviceSettingsUpdateBodyToJSON(v *ConsumerDeviceSettingsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
