package connector

import (
	"bytes"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type NotionConnector struct {
	ConnectorBase *model.NoteConnector[model.NotionExtraData]
	Client        *NotionClient
	UserId        string
	Repository    database.NoteConnectorMongoRepository[model.NotionExtraData]
}

func (n NotionConnector) Type() model.NoteConnectorType {
	return n.ConnectorBase.Type
}

func NewNotionConnector(userId, connectorId string) (NoteConnector, error) {
	repository := database.NewNoteConnectorRepository[model.NotionExtraData]()
	connector, err := repository.Get(userId, connectorId)
	if err != nil {
		return nil, err
	}

	return NotionConnector{
		Repository:    repository,
		ConnectorBase: connector,
		Client: &NotionClient{
			httpClient:    &http.Client{},
			Token:         connector.AccessToken,
			NotionVersion: "2022-06-28",
		},
		UserId: userId,
	}, nil
}

func (n NotionConnector) Name() string {
	return n.ConnectorBase.Name
}

func (n NotionConnector) UpdateConnectorName(name string) error {
	return n.Repository.UpdateName(n.ConnectorBase.ID.Hex(), n.UserId, name)
}

func (n NotionConnector) DeleteConnector() error {
	return n.Repository.Delete(n.ConnectorBase.ID.Hex(), n.UserId)
}

func (n NotionConnector) ConnectorID() *string {
	hex := n.ConnectorBase.ID.Hex()
	return &hex
}

func (n NotionConnector) DefaultDatabase() *string {
	defaultDatabase := n.ConnectorBase.DefaultDatabase
	return &defaultDatabase
}

func (n NotionConnector) DatabaseList() ([]*model.DatabaseType, error) {
	url := "https://api.notion.com/v1/search"

	requestBody, err := json.Marshal(map[string]interface{}{
		"filter": map[string]string{
			"value":    "database",
			"property": "object",
		},
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, err
	}

	resp, err := n.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err = HandleResponse(resp); err != nil {
		return nil, err
	}

	var searchResponse SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResponse); err != nil {
		return nil, err
	}

	var databases []*model.DatabaseType
	for _, db := range searchResponse.Results {
		var name string
		if len(db.Title) > 0 {
			name = db.Title[0].PlainText
		} else {
			name = db.ID
		}

		databases = append(databases, &model.DatabaseType{
			ID:   db.ID,
			Name: name,
		})
	}

	return databases, nil
}

func (n NotionConnector) UpdateDefaultDatabase(newDefaultDatabaseId string) error {
	return n.Repository.UpdateDefaultDb(n.ConnectorBase.ID.Hex(), n.UserId, newDefaultDatabaseId)
}

func (n NotionConnector) AddNote(transcriptId, databaseId string) error {
	return AddNote(n, transcriptId, databaseId, n.UserId, n.Type())
}

func (n NotionConnector) CreateNote(title, databaseId string) (string, error) {
	url := "https://api.notion.com/v1/pages"

	requestBody, err := createNoteRequestBody(title, databaseId)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return "", err
	}

	resp, err := n.Client.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if err = HandleResponse(resp); err != nil {
		return "", err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	return result["id"].(string), nil
}

func createNoteRequestBody(title string, databaseId string) ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"parent": map[string]string{
			"database_id": databaseId,
		},
		"properties": map[string]interface{}{
			"title": []map[string]interface{}{
				{
					"text": map[string]string{
						"content": title,
					},
				},
			},
		},
	})
}

func (n NotionConnector) UpdateNote(noteId, content string) error {
	url := fmt.Sprintf("https://api.notion.com/v1/blocks/%v/children", noteId)

	requestBody, err := updateNoteBody(content)
	if err != nil {
		return errortracking.Tracker.CaptureError(fmt.Errorf("error updateNoteBody Notion: %v", err), nil)
	}

	req, err := http.NewRequest("PATCH", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return errortracking.Tracker.CaptureError(fmt.Errorf("error Update Note request Notion: %v", err), nil)
	}

	resp, err := n.Client.Do(req)
	if err != nil {
		return errortracking.Tracker.CaptureError(fmt.Errorf("error Update Note send request Notion: %v", err), nil)
	}
	defer resp.Body.Close()

	if err = HandleResponse(resp); err != nil {
		return err
	}

	return nil
}

func updateNoteBody(content string) ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"children": []map[string]interface{}{
			{
				"object": "block",
				"type":   "paragraph",
				"paragraph": map[string]interface{}{
					"rich_text": []map[string]interface{}{
						{
							"type": "text",
							"text": map[string]string{
								"content": content,
							},
						},
					},
				},
			},
		},
	})
}

type DatabaseObjectResponse struct {
	Object string `json:"object"`
	ID     string `json:"id"`
	Title  []struct {
		PlainText string `json:"plain_text"`
	} `json:"title"`
}

type SearchResponse struct {
	Results []DatabaseObjectResponse `json:"results"`
}

type NotionClient struct {
	httpClient    *http.Client
	Token         string
	NotionVersion string
}

func (c *NotionClient) Do(req *http.Request) (*http.Response, error) {
	req.Header.Add("Authorization", "Bearer "+c.Token)
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Notion-Version", c.NotionVersion)
	return c.httpClient.Do(req)
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func HandleResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return errortracking.Tracker.CaptureError(fmt.Errorf("failed to read response body: %v", err), nil)
		}

		var errorResp ErrorResponse
		if err := json.Unmarshal(body, &errorResp); err != nil {
			return errortracking.Tracker.CaptureError(fmt.Errorf("failed to unmarshal error response: %v", err), nil)
		}

		return errortracking.Tracker.CaptureError(fmt.Errorf("received error with status %v from server: %v", resp.StatusCode, errorResp.Error), nil)
	}

	return nil
}
