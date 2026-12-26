package devices

import (
	"encoding/json"
	"time"
)

// ConsumersDevicesAssignOutputAssignedConsumerProfile - Consumer profile an admin assigned a `pending` device to, with the name and email to show for it. `null` when nobody was assigned.
type ConsumersDevicesAssignOutputAssignedConsumerProfile struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address.
	Email string `json:"email"`
}

// ConsumersDevicesAssignOutputEnrollmentToken - Enrollment token the device was installed with, with the name to show for it. `null` for devices enrolled by signing in.
type ConsumersDevicesAssignOutputEnrollmentToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConsumersDevicesAssignOutputClients represents the consumers devices assign output clients type.
type ConsumersDevicesAssignOutputClients struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Key - Which AI tool this entry is for.
	Key string `json:"key"`
	// Name - The AI tool name.
	Name string `json:"name"`
	// Detected - Whether the device found this AI tool at its last check-in.
	Detected bool `json:"detected"`
	// Installable - Whether Metorial Desktop can configure this AI tool on the device.
	Installable bool `json:"installable"`
	// SupportsSkills - Whether Metorial Desktop can link skills into this AI tool.
	SupportsSkills bool `json:"supports_skills"`
	// Enabled - Whether Metorial Desktop keeps this AI tool configured. Detected tools are enabled until turned off.
	Enabled bool `json:"enabled"`
	// ExcludedMagicMcpServerIds - Magic MCP servers not installed into this AI tool. Servers not listed here are installed, including ones granted later.
	ExcludedMagicMcpServerIds []string `json:"excluded_magic_mcp_server_ids"`
	// ExcludedSkillIds - Skills not linked into this AI tool. Skills not listed here are linked, including ones granted later.
	ExcludedSkillIds []string `json:"excluded_skill_ids"`
}

// ConsumersDevicesAssignOutputDetections represents the consumers devices assign output detections type.
type ConsumersDevicesAssignOutputDetections struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ToolKey - Catalog key of the AI tool.
	ToolKey string `json:"tool_key"`
	// ToolName - Name of the AI tool in the detection catalog.
	ToolName string `json:"tool_name"`
	// State - `running` when a process of the tool was found running, otherwise `installed`.
	State string `json:"state"`
	// Confidence - How sure the device is that the tool is present: `high` when two or more kinds of signal matched, `low` when only a process or only an executable on the `PATH` matched, otherwise `medium`.
	Confidence string `json:"confidence"`
	// SignalKinds - Kinds of signal that matched: `config_dir`, `app`, `path` (an executable on the `PATH`), `ide_extension` or `process`.
	SignalKinds []string `json:"signal_kinds"`
	// Version - Version of the tool as installed. `null` when the device could not read it.
	Version *string `json:"version,omitempty"`
	// Stale - `true` when the device has sent no detection report for 30 days. Stale detections are not counted on AI tools.
	Stale bool `json:"stale"`
	// FirstSeenAt - When a report from this device first listed the tool.
	FirstSeenAt time.Time `json:"first_seen_at"`
	// LastSeenAt - When the latest report that listed the tool was generated on the device.
	LastSeenAt time.Time `json:"last_seen_at"`
}

// ConsumersDevicesAssignOutput represents the consumers devices assign output type.
type ConsumersDevicesAssignOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `active` while signed in. `signed_out` after signing out in the app. `revoked` after a revoke. `pending` until a person signs in on a device an enrollment token installed.
	Status string `json:"status"`
	// ConsumerProfileId - Consumer profile that enrolled the device by signing in. `null` while the device is `pending`, and for a `pending` device that was revoked.
	ConsumerProfileId *string `json:"consumer_profile_id,omitempty"`
	// AssignedConsumerProfileId - Consumer profile an admin assigned a `pending` device to. The device becomes theirs when that person signs in on it. `null` when nobody was assigned.
	AssignedConsumerProfileId *string `json:"assigned_consumer_profile_id,omitempty"`
	// AssignedConsumerProfile - Consumer profile an admin assigned a `pending` device to, with the name and email to show for it. `null` when nobody was assigned.
	AssignedConsumerProfile *ConsumersDevicesAssignOutputAssignedConsumerProfile `json:"assigned_consumer_profile,omitempty"`
	// EnrollmentTokenId - Enrollment token the device was installed with. `null` for devices enrolled by signing in.
	EnrollmentTokenId *string `json:"enrollment_token_id,omitempty"`
	// EnrollmentToken - Enrollment token the device was installed with, with the name to show for it. `null` for devices enrolled by signing in.
	EnrollmentToken *ConsumersDevicesAssignOutputEnrollmentToken `json:"enrollment_token,omitempty"`
	// Name - The computer name reported by the device.
	Name string `json:"name"`
	// Os - The operating system reported by the device.
	Os string `json:"os"`
	// Arch - The CPU architecture reported by the device.
	Arch string `json:"arch"`
	// AppVersion - The Metorial Desktop version running on the device.
	AppVersion string `json:"app_version"`
	// Clients - The AI tools the device reported, with what each one receives.
	Clients []ConsumersDevicesAssignOutputClients `json:"clients"`
	// Detections - AI tools found on the device by its latest detection report. Always empty while AI tool detection is off for the instance or not available to the organization; turning it off deletes what devices reported.
	Detections []ConsumersDevicesAssignOutputDetections `json:"detections"`
	// LastSeenAt - When the device last checked in.
	LastSeenAt time.Time `json:"last_seen_at"`
	// RevokedAt - When the device was revoked. Revoked devices stay listable.
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapConsumersDevicesAssignOutputFromJSON deserializes JSON data into a ConsumersDevicesAssignOutput.
func MapConsumersDevicesAssignOutputFromJSON(data []byte) (*ConsumersDevicesAssignOutput, error) {
	var v ConsumersDevicesAssignOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConsumersDevicesAssignOutputToJSON serializes a ConsumersDevicesAssignOutput to JSON.
func MapConsumersDevicesAssignOutputToJSON(v *ConsumersDevicesAssignOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConsumersDevicesAssignBody represents the consumers devices assign body type.
type ConsumersDevicesAssignBody struct {
	// ConsumerProfileId - Active consumer profile of this instance to assign the device to.
	ConsumerProfileId string `json:"consumer_profile_id"`
}

// MapConsumersDevicesAssignBodyFromJSON deserializes JSON data into a ConsumersDevicesAssignBody.
func MapConsumersDevicesAssignBodyFromJSON(data []byte) (*ConsumersDevicesAssignBody, error) {
	var v ConsumersDevicesAssignBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConsumersDevicesAssignBodyToJSON serializes a ConsumersDevicesAssignBody to JSON.
func MapConsumersDevicesAssignBodyToJSON(v *ConsumersDevicesAssignBody) ([]byte, error) {
	return json.Marshal(v)
}
