package main

import (
	auth "dictate-buddy-api/client"
	graph "dictate-buddy-api/delivery/my-graphql"
	"dictate-buddy-api/delivery/rest"
	"dictate-buddy-api/directive"
	"fmt"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/clerkinc/clerk-sdk-go/clerk"
	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/go-chi/chi/v5"
	_ "github.com/joho/godotenv/autoload"
	"log"
	"net/http"
	"os"
	"time"
)

const defaultPort = "8080"

func init() {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:         "https://56da5a8b0d5ed71985314c511020b98a@o4506706928795648.ingest.sentry.io/4506706930892800",
		Environment: os.Getenv("ENVIRONMENT"),
		ServerName:  "server",
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}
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

	r.Handle("/", playground.Handler("GraphQL playground", "/graphql"))
	r.Handle("/graphql", sentryHandler.Handle(graphQLHandler))
	r.HandleFunc("/audio-upload", sentryHandler.HandleFunc(rest.UploadAudio))
	r.HandleFunc("/notion-oauth-callback", sentryHandler.HandleFunc(rest.NotionOauthCallback))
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
