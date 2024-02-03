package model

import "go.mongodb.org/mongo-driver/bson/primitive"

type NoteConnector[T any] struct {
	ID              *primitive.ObjectID `json:"id,omitempty" bson:"_id"`
	Name            string              `json:"name" bson:"name"`
	UserId          string              `json:"userId" bson:"userId"`
	DefaultDatabase string              `json:"defaultDatabase" bson:"defaultDatabase"`
	Type            NoteConnectorType   `json:"type" bson:"type"`
	AccessToken     string              `json:"access_token" bson:"accessToken"`
	ExtraData       T                   `json:"extraData" bson:"extraData"`
}

type NotionExtraData struct {
	BotId         string `json:"bot_id" bson:"botId"`
	AccessToken   string `json:"access_token" bson:"accessToken"`
	WorkspaceIcon string `json:"workspace_icon" bson:"workspaceIcon"`
	WorkspaceName string `json:"workspace_name" bson:"workspaceName"`
	WorkspaceId   string `json:"workspace_id" bson:"workspaceId"`
}

type EvernoteExtraData struct {
}
