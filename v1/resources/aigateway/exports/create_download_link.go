package exports

import (
	"encoding/json"
	"time"
)

// AiGatewayExportsCreateDownloadLinkOutput represents the ai gateway exports create download link output type.
type AiGatewayExportsCreateDownloadLinkOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// FileId - File this link downloads.
	FileId string `json:"file_id"`
	// Url - Public URL for downloading the file.
	Url string `json:"url"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// ExpiresAt - When the link stops working. `null` if it never expires.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// MapAiGatewayExportsCreateDownloadLinkOutputFromJSON deserializes JSON data into a AiGatewayExportsCreateDownloadLinkOutput.
func MapAiGatewayExportsCreateDownloadLinkOutputFromJSON(data []byte) (*AiGatewayExportsCreateDownloadLinkOutput, error) {
	var v AiGatewayExportsCreateDownloadLinkOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayExportsCreateDownloadLinkOutputToJSON serializes a AiGatewayExportsCreateDownloadLinkOutput to JSON.
func MapAiGatewayExportsCreateDownloadLinkOutputToJSON(v *AiGatewayExportsCreateDownloadLinkOutput) ([]byte, error) {
	return json.Marshal(v)
}
