package my_graphql

import (
	"context"
	c "dictate-buddy-api/client"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
)

var userRepository = database.NewUserRepository()

func (r *mutationResolver) CreateUser(ctx context.Context, email string, firstName string, lastName string, userID string) (bool, error) {
	err := userRepository.Create(email, lastName, firstName, userID)
	return true, err
}

func (r *mutationResolver) DeleteUser(ctx context.Context) (bool, error) {
	userId := c.GetUserIdFromContext(ctx)
	err := userRepository.Delete(userId)
	return true, err
}

func (r *queryResolver) User(ctx context.Context) (*model.User, error) {
	userId := c.GetUserIdFromContext(ctx)
	return userRepository.Get(userId)
}
