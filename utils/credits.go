package utils

import (
	"dictate-buddy-api/model"
)

func HasEnoughCredits(subscriptionSettings model.UserSubscriptionSettings, durationInMinutes int) bool {
	totalCredits := subscriptionSettings.SubscriptionCredit + subscriptionSettings.ExtraCredit + subscriptionSettings.FreeCredit
	return totalCredits >= durationInMinutes
}

func DeductCredits(subscriptionSettings model.UserSubscriptionSettings, durationInMinutes int) model.UserSubscriptionSettingsInput {
	input := model.UserSubscriptionSettingsInput{
		Status:             subscriptionSettings.Status,
		FreeCredit:         &subscriptionSettings.FreeCredit,
		SubscriptionCredit: &subscriptionSettings.SubscriptionCredit,
		ExtraCredit:        &subscriptionSettings.ExtraCredit,
	}

	durationInMinutes = deductFromCredit(input.FreeCredit, durationInMinutes)
	if durationInMinutes > 0 {
		durationInMinutes = deductFromCredit(input.SubscriptionCredit, durationInMinutes)
	}
	if durationInMinutes > 0 {
		deductFromCredit(input.ExtraCredit, durationInMinutes)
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
