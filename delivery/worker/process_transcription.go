package worker

import (
	c "dictate-buddy-api/client"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
	"time"
)

func ProcessTranscription(message model.TranscriptionMessage) error {
	c.AddStartTranscriptionEvent(message.TranscriptionID, len(message.FileNames))
	startTranscriptTime := time.Now()
	for _, fileName := range message.FileNames {
		if err := process(message.TranscriptionID, fileName, message.UserID); err != nil {
			return errortracking.Tracker.CaptureError(fmt.Errorf("error processing file %s: %v", fileName, err), nil)
		}
	}

	timeToTranscribe := time.Now().Sub(startTranscriptTime).Seconds()
	c.AddEndTranscriptionEvent(message.TranscriptionID, timeToTranscribe, message.DurationInSeconds)

	if err := updateTranscriptMeta(message.TranscriptionID, message.UserID); err != nil {
		return err
	}
	return nil
}

func process(transcriptId, fileName, userId string) error {
	transcriptSegmentRepository := database.NewTranscriptSegmentRepository()
	if exist := transcriptSegmentRepository.Exist(fileName, transcriptId); exist == true {
		return nil
	}

	var err error
	text, err := c.Transcribe(fileName, transcriptId)
	if err != nil {
		return err
	}

	if err = database.NewTranscriptRepository().UpdateFileStatusTranscribed(transcriptId, fileName); err != nil {
		return err
	}

	newSegment := model.TranscriptionSegment{
		CreatedAt:    time.Now(),
		FileName:     fileName,
		Text:         text,
		TranscriptID: database.IDToObjectID(transcriptId),
		UserID:       userId,
	}
	if err = transcriptSegmentRepository.Create(newSegment); err != nil {
		return err
	}

	return nil
}

func updateTranscriptMeta(transcriptId, userId string) error {
	var segment model.TranscriptionSegment
	var title string
	result, err := database.NewTranscriptSegmentRepository().GetMany(0, 1, transcriptId)
	if err != nil {
		return err
	}

	segment = *result.TranscriptSegments[0]
	title = c.GenerateTitle(segment.Text)
	transcriptRepository := database.NewTranscriptRepository()
	err = transcriptRepository.UpdateTitle(title, userId, transcriptId)
	if err != nil {
		return err
	}
	err = transcriptRepository.UpdateStatus(model.TranscriptStatusDone, userId, database.IDToObjectID(transcriptId))
	if err != nil {
		return err
	}

	return nil
}
