package utils

import (
	"dictate-buddy-api/model"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestHasEnoughCredits_No(t *testing.T) {
	s := model.UserSubscriptionSettings{
		FreeCredit:         5,
		SubscriptionCredit: 10,
		ExtraCredit:        10,
	}
	assert.Equal(t, false, HasEnoughCredits(s, 26))
}

func TestHasEnoughCredits_Yes(t *testing.T) {
	s := model.UserSubscriptionSettings{
		FreeCredit:         8,
		SubscriptionCredit: 8,
		ExtraCredit:        8,
	}
	assert.Equal(t, true, HasEnoughCredits(s, 20))
}

func TestHasEnoughCredits_Yes_Even(t *testing.T) {
	s := model.UserSubscriptionSettings{
		FreeCredit:         8,
		SubscriptionCredit: 8,
		ExtraCredit:        8,
	}
	assert.Equal(t, true, HasEnoughCredits(s, 24))
}

func TestDeductFreeCreditOnly(t *testing.T) {
	settings := model.UserSubscriptionSettings{
		FreeCredit:         10,
		SubscriptionCredit: 20,
		ExtraCredit:        30,
	}
	input := DeductCredits(settings, 5)
	assert.Equal(t, 5, *input.FreeCredit, "FreeCredit should be deducted correctly")
	assert.Equal(t, 20, *input.SubscriptionCredit, "SubscriptionCredit should remain unchanged")
	assert.Equal(t, 30, *input.ExtraCredit, "ExtraCredit should remain unchanged")
}

func TestDeductFromFreeAndSubscriptionCredit(t *testing.T) {
	settings := model.UserSubscriptionSettings{
		FreeCredit:         10,
		SubscriptionCredit: 20,
		ExtraCredit:        30,
	}
	input := DeductCredits(settings, 25)
	assert.Equal(t, 0, *input.FreeCredit, "FreeCredit should be fully deducted")
	assert.Equal(t, 5, *input.SubscriptionCredit, "SubscriptionCredit should be deducted correctly")
	assert.Equal(t, 30, *input.ExtraCredit, "ExtraCredit should remain unchanged")
}

func TestDeductFromAllCredits(t *testing.T) {
	settings := model.UserSubscriptionSettings{
		FreeCredit:         10,
		SubscriptionCredit: 20,
		ExtraCredit:        30,
	}
	input := DeductCredits(settings, 60)
	assert.Equal(t, 0, *input.FreeCredit, "FreeCredit should be fully deducted")
	assert.Equal(t, 0, *input.SubscriptionCredit, "SubscriptionCredit should be fully deducted")
	assert.Equal(t, 0, *input.ExtraCredit, "ExtraCredit should be fully deducted")
}

func TestDeductZero(t *testing.T) {
	settings := model.UserSubscriptionSettings{
		FreeCredit:         10,
		SubscriptionCredit: 20,
		ExtraCredit:        30,
	}
	input := DeductCredits(settings, 0)
	assert.Equal(t, 10, *input.FreeCredit, "FreeCredit should remain unchanged")
	assert.Equal(t, 20, *input.SubscriptionCredit, "SubscriptionCredit should remain unchanged")
	assert.Equal(t, 30, *input.ExtraCredit, "ExtraCredit should remain unchanged")
}
