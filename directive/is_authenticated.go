package directive

import (
	"context"
	"github.com/99designs/gqlgen/graphql"
	"github.com/clerkinc/clerk-sdk-go/clerk"
	"github.com/vektah/gqlparser/gqlerror"
)

func IsAuthenticatedDirective(ctx context.Context, obj interface{}, next graphql.Resolver) (res interface{}, err error) {
	_, ok := clerk.SessionFromContext(ctx)
	if !ok {
		return nil, &gqlerror.Error{
			Message: "User not authenticated",
			Extensions: map[string]interface{}{
				"code": "UNAUTHENTICATED",
				"http": map[string]interface{}{"status": 401},
			},
		}
	}

	return next(ctx)
}
