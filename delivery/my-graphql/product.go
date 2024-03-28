package my_graphql

import (
	"context"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils"
)

func (r *queryResolver) Products(ctx context.Context) ([]*model.ProductDetails, error) {
	return database.NewProductRepository().GetAll()
}

func (r *queryResolver) GetFreeCreditAmountInSeconds(ctx context.Context) (int, error) {
	return utils.DefaultFreeCreditInSeconds, nil
}
