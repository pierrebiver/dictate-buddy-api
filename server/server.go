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
	"github.com/go-chi/chi/v5"
	_ "github.com/joho/godotenv/autoload"
	"log"
	"net/http"
	"os"
	"time"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	r := chi.NewRouter()

	r.Use(clerk.WithSessionV2(auth.AuthClient))

	config := graph.Config{Resolvers: &graph.Resolver{}}
	config.Directives.Authorized = directive.IsAuthenticatedDirective

	graphQLHandler := handler.NewDefaultServer(graph.NewExecutableSchema(config))
	if os.Getenv("ENVIRONMENT") == "development" {
		graphQLHandler.Use(extension.Introspection{})
	}

	r.Handle("/", playground.Handler("GraphQL playground", "/graphql"))
	r.Handle("/graphql", graphQLHandler)
	r.HandleFunc("/audio-upload", rest.UploadAudio)
	r.HandleFunc("/notion-oauth-callback", rest.NotionOauthCallback)
	srv := &http.Server{
		Addr: fmt.Sprintf(":%s", port),
		// Good practice to set timeouts to avoid Slowloris attacks.
		WriteTimeout: time.Second * 15,
		ReadTimeout:  time.Second * 15,
		IdleTimeout:  time.Second * 60,
		Handler:      r,
	}

	log.Printf("Up and running on port: %v ", port)
	log.Fatal(srv.ListenAndServe())
}
