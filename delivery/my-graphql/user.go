package my_graphql

import (
	"context"
	c "dictate-buddy-api/client"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"time"
)

var userRepository = database.NewUserRepository()

func (r *mutationResolver) CreateUser(ctx context.Context, email string, firstName string, lastName string, userID string) (bool, error) {
	err := userRepository.Create(email, firstName, lastName, userID)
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

func (r *mutationResolver) StartUserSubscription(ctx context.Context, entitlementID string) (bool, error) {
	userId := c.GetUserIdFromContext(ctx)

	subscriptionDetails, err := database.NewProductRepository().GetByEntitlement(entitlementID)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"entitlementID": entitlementID, "userId": userId})
		return false, err
	}

	now := time.Now()
	subscription := model.UserSubscriptionSettingsInput{
		SubscribedAt:       &now,
		SubscriptionCredit: &subscriptionDetails.Credit,
		Plan:               subscriptionDetails.Plan,
		Status:             model.SubscriptionStatusToBeValidated,
	}
	return true, userRepository.UpdateSubscription(userId, subscription)
}
