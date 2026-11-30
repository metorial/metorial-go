package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/consumerdevicesettings"
)

// ConsumerDeviceSettingsEndpoint provides access to consumer device settings decide what Metorial Desktop monitors on enrolled devices in an instance and how it connects their AI tools. AI tool detection stays off until an admin accepts its privacy notice.
type ConsumerDeviceSettingsEndpoint struct {
	client *endpoint.Client
}

// NewConsumerDeviceSettingsEndpoint creates a new ConsumerDeviceSettingsEndpoint.
func NewConsumerDeviceSettingsEndpoint(client *endpoint.Client) *ConsumerDeviceSettingsEndpoint {
	return &ConsumerDeviceSettingsEndpoint{client: client}
}

// ConsumerDeviceSettingsEndpointUpdateBody contains the request body for Update.
type ConsumerDeviceSettingsEndpointUpdateBody struct {
	// AiToolDetectionEnabled - When `true`, Metorial Desktop looks for AI tools on enrolled devices and reports them. Fails with 412 until the privacy notice is accepted. Only a user signed in to the dashboard can set `true`; API keys get 403. Refused with 403 while the organization has no AI tool detection.
	AiToolDetectionEnabled *bool `json:"ai_tool_detection_enabled,omitempty"`
	// PrivacyNoticeAccepted - `true` records that you accepted the privacy notice for AI tool detection; accepting again keeps the first acceptance time. Only a user signed in to the dashboard can accept; API keys get 403. `false` withdraws it, which requires detection to be off. Refused with 403 while the organization has no AI tool detection.
	PrivacyNoticeAccepted *bool `json:"privacy_notice_accepted,omitempty"`
	// ConnectionMode - How AI tools connect to integrations Metorial Desktop installs from now on. `local_proxy` keeps secrets out of their config files; `direct` writes them there. Only dashboard users can set `direct`.
	ConnectionMode *string `json:"connection_mode,omitempty"`
}

// Get retrieves the consumer device settings of the instance.
func (e *ConsumerDeviceSettingsEndpoint) Get(instanceId string) (*consumerdevicesettings.ConsumerDeviceSettingsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "consumer-device-settings"},
	}
	var result consumerdevicesettings.ConsumerDeviceSettingsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates the consumer device settings of the instance. Omitted fields keep their current value. Devices pick up the change at their next check-in. Setting `connection_mode` to `direct` requires a user signed in to the dashboard; API keys get 403.
func (e *ConsumerDeviceSettingsEndpoint) Update(instanceId string, body *ConsumerDeviceSettingsEndpointUpdateBody) (*consumerdevicesettings.ConsumerDeviceSettingsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "consumer-device-settings"},
		Body: body,
	}
	var result consumerdevicesettings.ConsumerDeviceSettingsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
