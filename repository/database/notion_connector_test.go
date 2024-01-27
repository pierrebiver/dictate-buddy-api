package database

import (
	"context"
	"dictate-buddy-api/model"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
)

func TestNotionConnectorMongoRepository_Get(t *testing.T) {
	notionRepository := NotionConnectorMongoRepository{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_Get",
	}
	id := primitive.NewObjectID()
	notionConnector := model.NotionConnector{
		UserId:          "user1",
		ID:              &id,
		DefaultDatabase: "db1",
		AccessToken:     "token1",
		BotId:           "bot1",
		WorkspaceIcon:   "icon1",
		WorkspaceName:   "workspace1",
		WorkspaceId:     "workspaceId1",
	}
	_, err := notionRepository.Database.Collection(notionRepository.CollectionName).InsertOne(context.TODO(), notionConnector)
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	result, err := notionRepository.Get(notionConnector.UserId, notionConnector.ID.Hex())
	if err != nil {
		t.Fatalf("Failed to get notionConnector: %v", err)
	}

	assert.Equal(t, notionConnector, *result)
}

func TestNotionConnectorMongoRepository_Delete(t *testing.T) {
	notionRepository := NotionConnectorMongoRepository{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_Delete",
	}

	id := primitive.NewObjectID()
	notionConnector := model.NotionConnector{
		ID:              &id,
		UserId:          "user1",
		DefaultDatabase: "db1",
		AccessToken:     "token1",
		BotId:           "bot1",
		WorkspaceIcon:   "icon1",
		WorkspaceName:   "workspace1",
		WorkspaceId:     "workspaceId1",
	}
	_, err := notionRepository.Database.Collection(notionRepository.CollectionName).InsertOne(context.TODO(), notionConnector)
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	if err = notionRepository.Delete(id.Hex(), notionConnector.UserId); err != nil {
		t.Fatalf("Failed to delete test data: %v", err)
	}

	count, err := notionRepository.Database.Collection(notionRepository.CollectionName).CountDocuments(context.TODO(), bson.M{"_id": id, "userId": notionConnector.UserId})
	assert.Equal(t, int64(0), count)
	assert.NoError(t, err)
}

func TestNotionConnectorMongoRepository_UpdateDefaultDb(t *testing.T) {
	notionRepository := NotionConnectorMongoRepository{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_UpdateDefaultDb",
	}
	id := primitive.NewObjectID()
	notionConnector := model.NotionConnector{
		ID:              &id,
		UserId:          "user1",
		DefaultDatabase: "db1",
		AccessToken:     "token1",
		BotId:           "bot1",
		WorkspaceIcon:   "icon1",
		WorkspaceName:   "workspace1",
		WorkspaceId:     "workspaceId1",
	}
	_, err := notionRepository.Database.Collection(notionRepository.CollectionName).InsertOne(context.TODO(), notionConnector)
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	newDb := "newDb"
	if err = notionRepository.UpdateDefaultDb(notionConnector.ID.Hex(), notionConnector.UserId, newDb); err != nil {
		t.Fatalf("Failed to update default database: %v", err)
	}
	updatedNotion, _ := notionRepository.Get(notionConnector.UserId, notionConnector.ID.Hex())
	assert.Equal(t, newDb, updatedNotion.DefaultDatabase)
}

func TestNotionConnectorMongoRepository_Upsert(t *testing.T) {
	notionRepository := NotionConnectorMongoRepository{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_Upsert",
	}

	notionConnector := model.NotionConnector{
		UserId:          "user1",
		DefaultDatabase: "db1",
		AccessToken:     "token1",
		BotId:           "bot1",
		WorkspaceIcon:   "icon1",
		WorkspaceName:   "workspace1",
		WorkspaceId:     "workspaceId1",
	}
	if err := notionRepository.Create(notionConnector); err != nil {
		t.Fatalf("Failed to upsert notionConnector: %v", err)
	}
	count, err := notionRepository.Database.Collection(notionRepository.CollectionName).CountDocuments(context.TODO(), bson.M{"userId": notionConnector.UserId})
	assert.Equal(t, int64(1), count)
	assert.NoError(t, err)
}

func TestNotionConnectorMongoRepository_GetMany(t *testing.T) {
	notionRepository := NotionConnectorMongoRepository{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_GetMany",
	}
	id1 := primitive.NewObjectID()
	id2 := primitive.NewObjectID()
	notionConnector1 := model.NotionConnector{
		UserId:          "user1",
		ID:              &id1,
		DefaultDatabase: "db1",
		AccessToken:     "token1",
		BotId:           "bot1",
		WorkspaceIcon:   "icon1",
		WorkspaceName:   "workspace1",
		WorkspaceId:     "workspaceId1",
	}
	notionConnector2 := model.NotionConnector{
		UserId:          "user1",
		ID:              &id2,
		DefaultDatabase: "db2",
		AccessToken:     "token2",
		BotId:           "bot2",
		WorkspaceIcon:   "icon2",
		WorkspaceName:   "workspace2",
		WorkspaceId:     "workspaceId2",
	}
	_, err := notionRepository.Database.Collection(notionRepository.CollectionName).InsertMany(context.TODO(), []interface{}{
		notionConnector1,
		notionConnector2,
	})
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	results, err := notionRepository.GetMany(notionConnector1.UserId)
	if err != nil {
		t.Fatalf("Failed to get notionConnectors: %v", err)
	}

	assert.Equal(t, []model.NotionConnector{notionConnector1, notionConnector2}, results)
}
