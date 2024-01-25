package model

import "go.mongodb.org/mongo-driver/bson/primitive"

type NotionConnector struct {
	ID              *primitive.ObjectID `json:"id,omitempty" bson:"_id"`
	UserId          string              `json:"userId" bson:"userId"`
	DefaultDatabase string              `json:"defaultDatabase" bson:"defaultDatabase"`
	AccessToken     string              `json:"access_token" bson:"accessToken"`
	BotId           string              `json:"bot_id" bson:"botId"`
	WorkspaceIcon   string              `json:"workspace_icon" bson:"workspaceIcon"`
	WorkspaceName   string              `json:"workspace_name" bson:"workspaceName"`
	WorkspaceId     string              `json:"workspace_id" bson:"workspaceId"`
}
