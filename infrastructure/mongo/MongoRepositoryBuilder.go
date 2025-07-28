package mongo

import (
	"example_project/infrastructure/errors"
	loggerInterface "example_project/infrastructure/logger/interface"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoRepositoryBuilder struct {
	mongoDb        *mongo.Database
	logger         loggerInterface.Logger
	standAloneMode bool

	errors *errors.Errors
}

func NewMongoRepositoryBuilder() *MongoRepositoryBuilder {
	return &MongoRepositoryBuilder{
		errors: errors.NewErrors(),
	}
}

func (b *MongoRepositoryBuilder) MongoDB(mongoDb *mongo.Database) *MongoRepositoryBuilder {
	b.mongoDb = mongoDb
	return b
}

func (b *MongoRepositoryBuilder) StandAloneModeEnable(standAloneMode bool) *MongoRepositoryBuilder {
	b.standAloneMode = standAloneMode
	return b
}

func (b *MongoRepositoryBuilder) Logger(logger loggerInterface.Logger) *MongoRepositoryBuilder {
	b.logger = logger
	return b
}

func (b *MongoRepositoryBuilder) Build() (*MongoRepository, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	if b.errors.IsPresent() {
		return nil, b.errors
	}

	return b.createFromBuilder(), nil
}

func (b *MongoRepositoryBuilder) checkRequiredFields() {
	if b.mongoDb == nil {
		b.errors.AddError(ErrMongoDBIsRequired)
	}
	if b.logger == nil {
		b.errors.AddError(ErrLogPublisherIsRequired)
	}
}

func (b *MongoRepositoryBuilder) createFromBuilder() *MongoRepository {
	return &MongoRepository{
		mongoDb:        b.mongoDb,
		standAloneMode: b.standAloneMode,
		logger:         b.logger,
	}
}
