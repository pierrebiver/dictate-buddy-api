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
	notionRepository := NoteConnectorMongoRepository[model.NotionExtraData]{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_Get",
	}
	id := primitive.NewObjectID()
	notionConnector := model.NoteConnector[model.NotionExtraData]{
		UserId:          "user1",
		ID:              &id,
		DefaultDatabase: "db1",
		AccessToken:     "token1",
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
	notionRepository := NoteConnectorMongoRepository[model.NotionExtraData]{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_Delete",
	}

	id := primitive.NewObjectID()
	notionConnector := model.NoteConnector[model.NotionExtraData]{
		ID:              &id,
		UserId:          "user1",
		DefaultDatabase: "db1",
		AccessToken:     "token1",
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

func TestNotionConnectorMongoRepository_DeleteAll(t *testing.T) {
	notionRepository := NoteConnectorMongoRepository[model.NotionExtraData]{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_DeleteAll",
	}

	id := primitive.NewObjectID()
	notionConnectorToBeDeleted := model.NoteConnector[model.NotionExtraData]{
		ID:              &id,
		UserId:          "user1",
		DefaultDatabase: "db1",
		AccessToken:     "token1",
	}
	_, err := notionRepository.Database.Collection(notionRepository.CollectionName).InsertOne(context.TODO(), notionConnectorToBeDeleted)
	assert.NoError(t, err)

	id2 := primitive.NewObjectID()
	notionConnectorToStay := model.NoteConnector[model.NotionExtraData]{
		ID:              &id2,
		UserId:          "user2",
		DefaultDatabase: "db1",
		AccessToken:     "token1",
	}
	_, err = notionRepository.Database.Collection(notionRepository.CollectionName).InsertOne(context.TODO(), notionConnectorToStay)
	assert.NoError(t, err)

	err = notionRepository.DeleteAll(notionConnectorToBeDeleted.UserId)
	assert.NoError(t, err)

	count, err := notionRepository.Database.Collection(notionRepository.CollectionName).CountDocuments(context.TODO(), bson.M{})
	assert.Equal(t, int64(1), count)
	assert.NoError(t, err)
}

func TestNotionConnectorMongoRepository_UpdateDefaultDb(t *testing.T) {
	notionRepository := NoteConnectorMongoRepository[model.NotionExtraData]{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_UpdateDefaultDb",
	}
	id := primitive.NewObjectID()
	notionConnector := model.NoteConnector[model.NotionExtraData]{
		ID:              &id,
		UserId:          "user1",
		DefaultDatabase: "db1",
		AccessToken:     "token1",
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
	notionRepository := NoteConnectorMongoRepository[model.NotionExtraData]{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_Upsert",
	}

	notionConnector := model.NoteConnector[model.NotionExtraData]{
		UserId:          "user1",
		DefaultDatabase: "db1",
		AccessToken:     "token1",
	}
	if err := notionRepository.Create(notionConnector); err != nil {
		t.Fatalf("Failed to upsert notionConnector: %v", err)
	}
	count, err := notionRepository.Database.Collection(notionRepository.CollectionName).CountDocuments(context.TODO(), bson.M{"userId": notionConnector.UserId})
	assert.Equal(t, int64(1), count)
	assert.NoError(t, err)
}

func TestNotionConnectorMongoRepository_GetMany(t *testing.T) {
	notionRepository := NoteConnectorMongoRepository[model.NotionExtraData]{
		Database:       db,
		CollectionName: "TestNotionConnectorMongoRepository_GetMany",
	}
	id1 := primitive.NewObjectID()
	id2 := primitive.NewObjectID()
	notionConnector1 := model.NoteConnector[model.NotionExtraData]{
		UserId:          "user1",
		ID:              &id1,
		DefaultDatabase: "db1",
		AccessToken:     "token1",
	}
	notionConnector2 := model.NoteConnector[model.NotionExtraData]{
		UserId:          "user1",
		ID:              &id2,
		DefaultDatabase: "db2",
		AccessToken:     "token2",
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

	assert.Equal(t, []model.NoteConnector[model.NotionExtraData]{notionConnector1, notionConnector2}, results)
}

func TestNoteConnectorMongoRepository_UpdateName(t *testing.T) {
	notionRepository := NoteConnectorMongoRepository[model.NotionExtraData]{
		Database:       db,
		CollectionName: "TestNoteConnectorMongoRepository_UpdateName",
	}
	id := primitive.NewObjectID()
	notionConnector := model.NoteConnector[model.NotionExtraData]{
		ID:              &id,
		UserId:          "user1",
		DefaultDatabase: "db1",
		AccessToken:     "token1",
	}
	_, err := notionRepository.Database.Collection(notionRepository.CollectionName).InsertOne(context.TODO(), notionConnector)
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	newName := "newName"
	err = notionRepository.UpdateName(notionConnector.ID.Hex(), notionConnector.UserId, newName)
	assert.NoError(t, err)

	updatedNotion, _ := notionRepository.Get(notionConnector.UserId, notionConnector.ID.Hex())
	assert.Equal(t, newName, updatedNotion.Name)
}
