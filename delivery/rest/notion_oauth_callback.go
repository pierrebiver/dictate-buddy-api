package rest

import (
	"bytes"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/connector"
	"dictate-buddy-api/repository/database"
	"encoding/base64"
	"encoding/json"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
	"os"
)

func NotionOauthCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	notionTokenPayload, err := fetchNotionToken(code, state)
	if err != nil {
		http.Error(w, "Could not fetch Notion token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = database.NewNoteConnectorRepository[model.NotionExtraData]().Create(*notionTokenPayload)
	if err != nil {
		http.Error(w, "Could not update Notion token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Your Notion account has been successfully connected. You can close this window"))
}

func fetchNotionToken(code, userId string) (*model.NoteConnector[model.NotionExtraData], error) {
	clientId := os.Getenv("NOTION_CLIENT_ID")
	clientSecret := os.Getenv("NOTION_CLIENT_SECRET")
	redirectUri := os.Getenv("CONNECTOR_REDIRECT_URI")

	encoded := base64.StdEncoding.EncodeToString([]byte(clientId + ":" + clientSecret))
	payload := map[string]string{
		"grant_type":   "authorization_code",
		"code":         code,
		"redirect_uri": redirectUri,
	}
	payloadBuf := new(bytes.Buffer)
	json.NewEncoder(payloadBuf).Encode(payload)

	req, err := http.NewRequest("POST", "https://api.notion.com/v1/oauth/token", payloadBuf)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Notion-Version", "2022-06-28")
	req.Header.Add("Authorization", "Basic "+encoded)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if err := connector.HandleResponse(resp); err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var tokenResponse model.NotionExtraData

	err = json.NewDecoder(resp.Body).Decode(&tokenResponse)
	if err != nil {
		return nil, err
	}

	id := primitive.NewObjectID()
	noteConnector := model.NoteConnector[model.NotionExtraData]{
		ID:          &id,
		UserId:      userId,
		Name:        tokenResponse.WorkspaceName,
		Type:        model.NoteConnectorTypeNotion,
		AccessToken: tokenResponse.AccessToken,
		ExtraData:   tokenResponse,
	}
	return &noteConnector, nil
}
