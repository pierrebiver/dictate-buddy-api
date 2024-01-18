package rest

import (
	"dictate-buddy-api/client"
	"dictate-buddy-api/repository/database"
	"fmt"
	"net/http"
	"strconv"
)

func uploadAudio(w http.ResponseWriter, r *http.Request) {
	duration, _ := strconv.Atoi(r.URL.Query().Get("durationInSeconds"))
	transcriptionId := r.URL.Query().Get("transcriptionId")

	r.ParseMultipartForm(10 << 20)
	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error Retrieving the File: "+err.Error(), http.StatusInternalServerError)
		return
	}

	fileName := fileHeader.Filename
	defer file.Close()

	err = client.StorageFileUpload(file, fileName)
	if err != nil {
		http.Error(w, "Error Uploading the File: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = addTranscriptFileUlr(transcriptionId, fileName, duration)
	if err != nil {
		http.Error(w, "Error Updating DB: "+err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "File uploaded successfully")
}

func addTranscriptFileUlr(id, url string, durationInSeconds int) error {
	return database.NewTranscriptRepository().AddFileUrl(id, url, durationInSeconds)
}
