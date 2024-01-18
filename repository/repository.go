package repository

import (
	"dictate-buddy-api/model"
	"dictate-buddy-api/types"
)

type ConnectorRepository interface {
}

type UserRepository interface {
	Get(id string) (*model.User, error)
	Create(email, lastName, firstName, id string) error
	Delete(id string) error
}

type TranscriptRepository interface {
	Create(userId string) (*model.Transcript, error)
	Get(id, userId string) (*model.Transcript, error)
	Delete(id, userId string) error
	GetMany(skip, take int, userId, filter *string) (*model.TranscriptTotalCount, error)
	UpdateTitle(title, userId, id string) error
	AddFileUrl(id, url string, durationInSeconds int) error
	UpdateStatus(status model.TranscriptStatus, userId, id string) error
}

type TranscriptSegmentRepository interface {
	GetMany(skip, take int, transcriptId string) (*model.TranscriptSegmentTotalCount, error)
}

type NotionConnector interface {
	Upsert(response types.NotionTokenResponse) error
}
