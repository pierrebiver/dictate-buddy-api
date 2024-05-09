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
	_ = transcriptRepository.DeleteAll(userId)
	_ = transcriptSegmentRepository.DeleteAll(userId)
	//TODO remove note connectors too
	return true, err
}

func (r *queryResolver) User(ctx context.Context) (*model.User, error) {
	userId := c.GetUserIdFromContext(ctx)
	return userRepository.Get(userId)
}

func (r *mutationResolver) StartUserSubscription(ctx context.Context, entitlementID string, transaction model.TransactionInput) (bool, error) {
	userId := c.GetUserIdFromContext(ctx)

	subscriptionDetails, err := database.NewProductRepository().GetByEntitlement(entitlementID)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"entitlementID": entitlementID, "userId": userId})
		return false, err
	}

	err = database.NewTransactionRepository().Upsert(userId, transaction, false)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"entitlementID": entitlementID, "userId": userId})
	}

	now := time.Now()
	active := model.SubscriptionStatusActive
	subscription := model.UserSubscriptionSettingsInput{
		SubscribedAt:       &now,
		SubscriptionCredit: &subscriptionDetails.Credit,
		Plan:               subscriptionDetails.Plan,
		Status:             &active,
	}
	return true, userRepository.UpdateSubscription(userId, subscription)
}

func (r *mutationResolver) UserPurchaseCredits(ctx context.Context, packageID string, transaction model.TransactionInput) (bool, error) {
	userId := c.GetUserIdFromContext(ctx)

	productDetails, err := database.NewProductRepository().GetByPackage(packageID)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"packageID": packageID, "userId": userId})
		return false, err
	}

	err = database.NewTransactionRepository().Upsert(userId, transaction, false)
	if err != nil {
		errortracking.Tracker.CaptureError(err, map[string]string{"packageID": packageID, "userId": userId})
	}

	user, _ := database.NewUserRepository().Get(userId)
	fullCredit := user.SubscriptionSettings.ExtraCredit + productDetails.Credit
	subscription := model.UserSubscriptionSettingsInput{
		ExtraCredit: &fullCredit,
	}
	return true, userRepository.UpdateSubscription(userId, subscription)
}
