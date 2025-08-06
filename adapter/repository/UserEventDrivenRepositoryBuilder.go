package userRepository

import (
	"example_project/infrastructure/errors"
	logInterface "example_project/infrastructure/logger/interface"
	mongoInterface "example_project/infrastructure/mongo/interface"
)

type UserEventDrivenRepositoryBuilder struct {
	mongoRepo      mongoInterface.MongoRepository
	logger         logInterface.Logger
	collection     string
	errorProcessor *errorProcessor

	errors *errors.Errors
}

func NewUserEventDrivenRepositoryBuilder() *UserEventDrivenRepositoryBuilder {
	return &UserEventDrivenRepositoryBuilder{
		errors: errors.NewErrors(),
	}
}

func (b *UserEventDrivenRepositoryBuilder) MongoRepository(mongoRepo mongoInterface.MongoRepository) *UserEventDrivenRepositoryBuilder {
	b.mongoRepo = mongoRepo
	return b
}

func (b *UserEventDrivenRepositoryBuilder) Logger(logger logInterface.Logger) *UserEventDrivenRepositoryBuilder {
	b.logger = logger
	return b
}

func (b *UserEventDrivenRepositoryBuilder) Collection(collection string) *UserEventDrivenRepositoryBuilder {
	b.collection = collection
	return b
}

func (b *UserEventDrivenRepositoryBuilder) Build() (*UserEventDrivenRepository, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	b.errorProcessor = &errorProcessor{
		logger: b.logger,
	}

	return b.createFromBuilder(), nil
}

func (b *UserEventDrivenRepositoryBuilder) checkRequiredFields() {
	if b.mongoRepo == nil {
		b.errors.AddError(ErrMongoRepoIsRequired)
	}
	if b.logger == nil {
		b.errors.AddError(ErrLogPublisherIsRequired)
	}
	if b.collection == "" {
		b.errors.AddError(ErrCollectionIsRequired)
	}
}

func (b *UserEventDrivenRepositoryBuilder) createFromBuilder() *UserEventDrivenRepository {
	return &UserEventDrivenRepository{
		mongoRepo:      b.mongoRepo,
		logger:         b.logger,
		collection:     b.collection,
		errorProcessor: b.errorProcessor,
	}
}
