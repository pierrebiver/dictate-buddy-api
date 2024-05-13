package main

import (
	"dictate-buddy-api/client"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"fmt"
)

var transcriptRepo = database.NewTranscriptRepository()

func main() {
	t1 := createTranscripts()
	t2 := createTranscripts()
	t3 := createTranscripts()
	t4 := createTranscripts()
	t5 := createTranscripts()
	t6 := createTranscripts()

	client.PublishTranscriptMessage(t1, nil)
	client.PublishTranscriptMessage(t2, nil)
	client.PublishTranscriptMessage(t3, nil)
	client.PublishTranscriptMessage(t4, nil)
	client.PublishTranscriptMessage(t5, nil)
	client.PublishTranscriptMessage(t6, nil)

}

func createTranscripts() model.Transcript {
	t, e := transcriptRepo.Create("user_2YkaPN235bW4n4uxh0Pm6ujIN8N")
	if e != nil {
		fmt.Print(e)
	}
	e = transcriptRepo.AddFileUrl(t.ID.Hex(), "663cc89810dc0684546caaf2_0.m4a", 546)
	if e != nil {
		fmt.Print(e)
	}
	transcriptRepo.AddFileUrl(t.ID.Hex(), "663cc89810dc0684546caaf2_1.m4a", 546)
	transcriptRepo.AddFileUrl(t.ID.Hex(), "663cc89810dc0684546caaf2_2.m4a", 546)
	transcriptRepo.AddFileUrl(t.ID.Hex(), "663cc89810dc0684546caaf2_3.m4a", 546)

	t, e = transcriptRepo.Get(t.ID.Hex(), t.UserID)
	if e != nil {
		fmt.Print(e)
	}
	return *t
}
