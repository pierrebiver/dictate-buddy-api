package main

import (
	"cloud.google.com/go/pubsub"
	"context"
	"dictate-buddy-api/client"
	"dictate-buddy-api/delivery/worker"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/connector"
	"dictate-buddy-api/repository/database"
	"encoding/json"
	"github.com/getsentry/sentry-go"
	_ "github.com/joho/godotenv/autoload"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func init() {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:         "https://56da5a8b0d5ed71985314c511020b98a@o4506706928795648.ingest.sentry.io/4506706930892800",
		Environment: os.Getenv("ENVIRONMENT"),
		ServerName:  "worker",
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}
}

func main() {
	sigs := make(chan os.Signal, 1)
	done := make(chan bool, 1)

	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		listenToSubscription()
		done <- true
	}()

	log.Printf("Worker up and running")

	<-sigs
	log.Println("Interrupt signal received, shutting down...")

	client.PubsubClient.Close()
	database.Close()

	<-done
	log.Println("Worker shutdown gracefully")
}

func listenToSubscription() {
	subscription := client.TranscriptionSubscription

	cctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := subscription.Receive(cctx, processTranscription)
	if err != nil && err != context.Canceled {
		log.Fatalf("Could not receive messages: %v", err)
	}
}

func processTranscription(ctx context.Context, m *pubsub.Message) {
	var msg model.TranscriptionMessage

	if err := json.Unmarshal(m.Data, &msg); err != nil {
		log.Printf("Could not decode message data: %v\n", err)
		m.Nack()
		return
	}

	if err := worker.ProcessTranscription(msg); err != nil {
		m.Nack()
		return
	}
	m.Ack()

	exportToNoteTakingApp(msg)
}

func exportToNoteTakingApp(data model.TranscriptionMessage) {
	var wg sync.WaitGroup

	for _, c := range data.Connectors {
		wg.Add(1)

		go func(c *model.ConnectorInput) {
			defer wg.Done()

			noteConnector, _ := connector.GetNoteConnector(c.Type, data.UserID, c.ID)

			err := noteConnector.AddNote(data.TranscriptionID, c.DatabaseID)
			if err != nil {
				log.Printf("Error adding note: %+v", err)
			}
		}(c)
	}

	wg.Wait()
}
