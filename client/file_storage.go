package client

import (
	"cloud.google.com/go/storage"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
)

func StorageFileUpload(file multipart.File, fileName string) error {
	bucket := os.Getenv("GOOGLE_CLOUD_BUCKET_AUDIO_TO_TRANSCRIPT")
	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		return fmt.Errorf("storage.NewClient: %+v", err)
	}
	defer client.Close()

	wc := client.Bucket(bucket).Object(fileName).NewWriter(ctx)
	wc.ChunkSize = 0 // note retries are not supported for chunk size 0.

	if _, err = io.Copy(wc, file); err != nil {
		return fmt.Errorf("io.Copy: %+v", err)
	}

	if err := wc.Close(); err != nil {
		return fmt.Errorf("Writer.Close: %+v", err)
	}

	return nil
}

func GetAudioTranscriptBucketFileURI(fileName string) string {
	bucketName := os.Getenv("GOOGLE_CLOUD_BUCKET_AUDIO_TO_TRANSCRIPT")
	return fmt.Sprintf("https://storage.googleapis.com/%v/%v", bucketName, fileName)
}
