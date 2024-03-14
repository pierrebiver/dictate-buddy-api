package my_graphql

import (
	"context"
	c "dictate-buddy-api/client"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
)

type Resolver struct{}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type mutationResolver struct{ *Resolver }

type queryResolver struct{ *Resolver }

func (r *mutationResolver) CreateReport(ctx context.Context, description string, reportType model.ReportType) (bool, error) {
	userId := c.GetUserIdFromContext(ctx)
	return true, database.NewReportRepository().Create(userId, description, reportType)
}
