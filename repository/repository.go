package repository

import (
	"dictate-buddy-api/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ConnectorRepository interface {
}

type UserRepository interface {
	Get(id string) (*model.User, error)
	Create(email, firstName, lastName, id string) error
	Delete(id string) error
	UpdateSubscription(id string, subscription model.UserSubscriptionSettingsInput) error
}

type TranscriptRepository interface {
	Create(userId string) (*model.Transcript, error)
	Get(id, userId string) (*model.Transcript, error)
	Delete(id, userId string) error
	DeleteAll(userId string) error
	GetMany(skip, take int, userId, filter *string) (*model.TranscriptTotalCount, error)
	UpdateTitle(title, userId, id string) error
	AddFileUrl(id, url string, durationInSeconds int) error
	UpdateFileStatusTranscribed(id, fileName string) error
	UpdateStatus(status model.TranscriptStatus, userId string, id primitive.ObjectID) error
	UpdateNoteExporter(id string, exporter model.TranscriptExporter) error
	UpdateSummary(summary, userId, id string) error
}

type TranscriptSegmentRepository interface {
	Create(input model.TranscriptionSegment) error
	GetMany(skip, take int, transcriptId string) (*model.TranscriptSegmentTotalCount, error)
	Count(transcriptId string) int64
	Exist(fileName, transcriptId string) bool
	DeleteAll(userId string) error
}

type ProductRepository interface {
	GetByEntitlement(entitlementId string) (*model.ProductDetails, error)
	GetByPackage(packageId string) (*model.ProductDetails, error)
	GetAll() ([]*model.ProductDetails, error)
}

type ReportRepository interface {
	Create(userId, description string, reportType model.ReportType) error
}

type TransactionRepository interface {
	Upsert(userId string, transaction model.TransactionInput, validated bool) error
}

// FIXME Golang does not support generic in interface, for now we won't use this but its no big deal
//type NoteConnector interface {
//	Create(response model.NoteConnector) error
//	UpdateDefaultDb(id, userId, newDefaultDb string) error
//	Get(userId, connectorId string) (*model.NoteConnector[any], error)
//	Delete(id, userId string) error
//	GetMany(userId string) ([]model.NoteConnector[any], error)
//}
