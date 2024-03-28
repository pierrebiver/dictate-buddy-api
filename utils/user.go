package utils

import (
	"dictate-buddy-api/model"
	"time"
)

func IsUserSubscribed(userSettings model.UserSubscriptionSettings) bool {
	return userSettings.RenewalDate != nil && userSettings.RenewalDate.After(time.Now())
}

func HasEnoughCredits(subscriptionSettings model.UserSubscriptionSettings, durationInMinutes int) bool {
	totalCredits := subscriptionSettings.SubscriptionCredit + subscriptionSettings.ExtraCredit + subscriptionSettings.FreeCredit
	return totalCredits >= durationInMinutes
}

func HasNotEnoughCredits(subscriptionSettings model.UserSubscriptionSettings, durationInMinutes int) bool {
	return !HasEnoughCredits(subscriptionSettings, durationInMinutes)
}

func DeductCredits(subscriptionSettings model.UserSubscriptionSettings, durationInSeconds int) model.UserSubscriptionSettingsInput {
	input := model.UserSubscriptionSettingsInput{
		Status:             subscriptionSettings.Status,
		FreeCredit:         &subscriptionSettings.FreeCredit,
		SubscriptionCredit: &subscriptionSettings.SubscriptionCredit,
		ExtraCredit:        &subscriptionSettings.ExtraCredit,
	}

	durationInSeconds = deductFromCredit(input.FreeCredit, durationInSeconds)
	if durationInSeconds > 0 {
		durationInSeconds = deductFromCredit(input.SubscriptionCredit, durationInSeconds)
	}
	if durationInSeconds > 0 {
		deductFromCredit(input.ExtraCredit, durationInSeconds)
	}

	return input
}

func deductFromCredit(credit *int, amount int) int {
	hasEnoughCredit := *credit >= amount
	if hasEnoughCredit {
		*credit -= amount
		return 0
	}
	remaining := amount - *credit
	*credit = 0
	return remaining
}
