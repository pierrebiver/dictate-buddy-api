package main

import (
	"context"
	auth "dictate-buddy-api/client"
	graph "dictate-buddy-api/delivery/my-graphql"
	"dictate-buddy-api/delivery/rest"
	"dictate-buddy-api/delivery/webhooks"
	"dictate-buddy-api/directive"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/clerkinc/clerk-sdk-go/clerk"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-errors/errors"
	_ "github.com/joho/godotenv/autoload"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"log"
	"net/http"
	"os"
	"time"
)

const defaultPort = "8080"

func init() {
	errortracking.InitSentry("server")
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	r := chi.NewRouter()

	sentryHandler := sentryhttp.New(sentryhttp.Options{})

	r.Use(clerk.WithSessionV2(auth.AuthClient))

	config := graph.Config{Resolvers: &graph.Resolver{}}
	config.Directives.Authorized = directive.IsAuthenticatedDirective

	graphQLHandler := handler.NewDefaultServer(graph.NewExecutableSchema(config))
	if os.Getenv("ENVIRONMENT") != "production" {
		graphQLHandler.Use(extension.Introspection{})
	}

	graphQLHandler.SetRecoverFunc(func(ctx context.Context, err interface{}) error {
		errortracking.Tracker.CaptureError(errors.New(err), nil)
		return gqlerror.Errorf("Internal server error!")
	})

	r.Handle("/", playground.Handler("GraphQL playground", "/graphql"))
	r.Handle("/graphql", graphQLHandler)
	r.HandleFunc("/audio-upload", sentryHandler.HandleFunc(rest.UploadAudio))
	r.HandleFunc("/notion-oauth-callback", sentryHandler.HandleFunc(rest.NotionOauthCallback))
	r.HandleFunc("/revenuecat-webhook", sentryHandler.HandleFunc(webhooks.MainWebhookHandler))
	srv := &http.Server{
		Addr: fmt.Sprintf(":%s", port),
		// Good practice to set timeouts to avoid Slowloris attacks.
		WriteTimeout: time.Second * 15,
		ReadTimeout:  time.Second * 15,
		IdleTimeout:  time.Second * 60,
		Handler:      r,
	}

	log.Printf("Server up and running on port: %v ", port)
	log.Fatal(srv.ListenAndServe())
}
