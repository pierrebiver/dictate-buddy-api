package worker

import (
	c "dictate-buddy-api/client"
	"dictate-buddy-api/model"
	"dictate-buddy-api/repository/database"
	"dictate-buddy-api/utils/errortracking"
	"fmt"
	"time"
)

var transcriptRepository = database.NewTranscriptRepository()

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
	result, err := database.NewTranscriptSegmentRepository().GetMany(0, 7, transcriptId)
	if err != nil {
		return err
	}

	segment = *result.TranscriptSegments[0]
	err = updateTitle(transcriptId, userId, segment.Text)
	if err != nil {
		return err
	}

	err = updateSummary(transcriptId, userId, result.TranscriptSegments)
	if err != nil {
		return err
	}

	err = transcriptRepository.UpdateStatus(model.TranscriptStatusDone, userId, database.IDToObjectID(transcriptId))
	if err != nil {
		return err
	}

	return nil
}

func updateTitle(transcriptId, userId, text string) error {
	title := c.GenerateTitle(text)
	err := transcriptRepository.UpdateTitle(title, userId, transcriptId)
	return err
}

func updateSummary(transcriptId, userId string, segments []*model.TranscriptionSegment) error {
	fullText := ""
	for _, segment := range segments {
		fullText = fullText + segment.Text
	}
	summary := c.GenerateSummary(fullText)

	err := transcriptRepository.UpdateSummary(summary, userId, transcriptId)
	return err
}
