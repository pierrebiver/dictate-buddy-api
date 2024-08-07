package main

import (
	"cloud.google.com/go/pubsub"
	"context"
	"dictate-buddy-api/client"
	"dictate-buddy-api/delivery/worker"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/connector"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/getsentry/sentry-go"
	"github.com/go-chi/chi/v5"
	_ "github.com/joho/godotenv/autoload"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"
)

var defaultPort = "8080"

func init() {
	errortracking.InitSentry("worker")
}

func main() {
	sigs := make(chan os.Signal, 1)
	done := make(chan bool, 1)

	defer sentry.Flush(1 * time.Second)
	cctx, cancel := context.WithCancel(context.Background())

	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		listenToSubscription(cctx)
		done <- true
	}()
	log.Printf("Worker up and running")
	server := startHTTPServer()

	<-sigs
	log.Println("Interrupt signal received, shutting down...")
	cancel()
	<-done

	err := client.PubsubClient.Close()
	if err != nil {
		errortracking.Tracker.CaptureError(err, nil)
	}
	database.Close()

	server.Close()

	log.Println("Worker shutdown gracefully")
}

func startHTTPServer() *http.Server {
	port := os.Getenv("WORKER_PORT")
	if port == "" {
		port = defaultPort
	}
	r := chi.NewRouter()

	r.HandleFunc("/wake-up", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})

	srv := &http.Server{
		Addr: fmt.Sprintf(":%s", port),
		// Good practice to set timeouts to avoid Slowloris attacks.
		WriteTimeout: time.Second * 15,
		ReadTimeout:  time.Second * 15,
		IdleTimeout:  time.Second * 60,
		Handler:      r,
	}
	go func() {
		log.Printf("Worker server up and running on port: %v ", port)
		log.Fatal(srv.ListenAndServe())
	}()

	return srv
}

func listenToSubscription(ctx context.Context) {
	subscription := client.TranscriptionSubscription

	err := subscription.Receive(ctx, processTranscription)
	if err != nil && !errors.Is(err, context.Canceled) {
		errortracking.Tracker.CaptureError(fmt.Errorf("could not receive messages: %v", err), nil)
	}
}

func processTranscription(ctx context.Context, m *pubsub.Message) {
	var msg model.TranscriptionMessage

	defer recoverWithLogs(m)

	if err := json.Unmarshal(m.Data, &msg); err != nil {
		errortracking.Tracker.CaptureError(fmt.Errorf("Could not decode message data: %v\n", err), nil)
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

func recoverWithLogs(m *pubsub.Message) {
	if r := recover(); r != nil {
		buf := make([]byte, 1024)
		n := runtime.Stack(buf, false)
		// Store the stack trace along with the panic information
		fullStackTrace := fmt.Sprintf("%v\n%s", r, buf[:n])
		errortracking.Tracker.CaptureError(fmt.Errorf("worker error panic: %s", fullStackTrace), nil)
		m.Nack()
	}
}
