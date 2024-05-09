package model

type TranscriptionMessage struct {
	FileNames         []string          `json:"fileNames"`
	TranscriptionID   string            `json:"transcriptionId"`
	UserID            string            `json:"userId"`
	Connectors        []*ConnectorInput `json:"connectors,omitempty"`
	DurationInSeconds int               `json:"durationInSeconds"`
}
