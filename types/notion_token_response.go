package types

type NotionTokenResponse struct {
	UserId        string `json:"userId" bson:"userId"`
	AccessToken   string `json:"access_token" bson:"accessToken"`
	BotId         string `json:"bot_id" bson:"botId"`
	WorkspaceIcon string `json:"workspace_icon" bson:"workspaceIcon"`
	WorkspaceName string `json:"workspace_name" bson:"workspaceName"`
	WorkspaceId   string `json:"workspace_id" bson:"workspaceId"`
}
