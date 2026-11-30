package consumerdevicesettings

import (
	"encoding/json"
	"time"
)

// ConsumerDeviceSettingsGetOutput represents the consumer device settings get output type.
type ConsumerDeviceSettingsGetOutput struct {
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

// MapConsumerDeviceSettingsGetOutputFromJSON deserializes JSON data into a ConsumerDeviceSettingsGetOutput.
func MapConsumerDeviceSettingsGetOutputFromJSON(data []byte) (*ConsumerDeviceSettingsGetOutput, error) {
	var v ConsumerDeviceSettingsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConsumerDeviceSettingsGetOutputToJSON serializes a ConsumerDeviceSettingsGetOutput to JSON.
func MapConsumerDeviceSettingsGetOutputToJSON(v *ConsumerDeviceSettingsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
