package connector

import (
	"bytes"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type NotionConnector struct {
	ConnectorBase *NoteConnectorBase
	Client        *NotionClient
	UserId        string
}

var notionMongoRepository = database.NewNoteConnectorRepository[model.NotionExtraData]()

func (n NotionConnector) Type() model.NoteConnectorType {
	return n.ConnectorBase.ConnectorType
}

func NewNotionConnector(userId, connectorId string) (NoteConnector, error) {
	connector, err := notionMongoRepository.Get(userId, connectorId)
	if err != nil {
		return nil, err
	}

	return NotionConnector{
		ConnectorBase: &NoteConnectorBase{
			DefaultDatabase: &connector.DefaultDatabase,
			ID:              connector.ID.Hex(),
			ConnectorType:   model.NoteConnectorTypeNotion,
		},
		Client: &NotionClient{
			httpClient:    &http.Client{},
			Token:         connector.AccessToken,
			NotionVersion: "2022-06-28",
		},
		UserId: userId,
	}, nil
}

func (n NotionConnector) DeleteConnector() error {
	return notionMongoRepository.Delete(n.ConnectorBase.ID, n.UserId)
}

func (n NotionConnector) ConnectorID() *string {
	return &n.ConnectorBase.ID
}

func (n NotionConnector) DefaultDatabase() *string {
	return n.ConnectorBase.DefaultDatabase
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
	return notionMongoRepository.UpdateDefaultDb(n.ConnectorBase.ID, n.UserId, newDefaultDatabaseId)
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
	url := fmt.Sprintf("https://api.notion.com/v1/blocks/%s/children", noteId)

	requestBody, err := updateNoteBody(content)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return err
	}

	resp, err := n.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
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
