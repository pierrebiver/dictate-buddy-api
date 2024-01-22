package database

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type UserMongoRepository struct {
	Database       *mongo.Database
	CollectionName string
}

func NewUserRepository() repository.UserRepository {
	return UserMongoRepository{
		Database:       GetDatabase(),
		CollectionName: "User",
	}
}

func (u UserMongoRepository) Get(id string) (*model.User, error) {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := u.Database

	var user model.User
	err := db.Collection(u.CollectionName).FindOne(ctx, bson.M{"_id": IDToObjectID(id)}).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (u UserMongoRepository) Create(email, lastName, firstName, id string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
	db := u.Database

	user := model.User{
		CreatedAt: time.Now(),
		Email:     email,
		FirstName: firstName,
		ID:        IDToObjectID(id),
		LastName:  lastName,
	}
	_, err := db.Collection(u.CollectionName).InsertOne(ctx, user)
	return err
}

func (u UserMongoRepository) Delete(id string) error {
	var ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	_, err := u.Database.Collection(u.CollectionName).DeleteOne(ctx, bson.M{"_id": IDToObjectID(id)})
	return err
}
