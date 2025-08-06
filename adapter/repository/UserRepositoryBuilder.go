package userRepository

import (
	"example_project/infrastructure/errors"
	logInterface "example_project/infrastructure/logger/interface"
	mongoInterface "example_project/infrastructure/mongo/interface"
)

type UserRepositoryBuilder struct {
	userRepository *UserRepository
	errors         *errors.Errors
}

func NewUserRepositoryBuilder() *UserRepositoryBuilder {
	return &UserRepositoryBuilder{
		userRepository: &UserRepository{},
		errors:         errors.NewErrors(),
	}
}

func (b *UserRepositoryBuilder) MongoRepository(mongoRepo mongoInterface.MongoRepository) *UserRepositoryBuilder {
	b.userRepository.mongoRepo = mongoRepo
	return b
}

func (b *UserRepositoryBuilder) Logger(logger logInterface.Logger) *UserRepositoryBuilder {
	b.userRepository.logger = logger
	return b
}

func (b *UserRepositoryBuilder) Collection(collection string) *UserRepositoryBuilder {
	b.userRepository.collection = collection
	return b
}

func (b *UserRepositoryBuilder) Build() (*UserRepository, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	b.userRepository.errorProcessor = &errorProcessor{
		logger: b.userRepository.logger,
	}

	return b.userRepository, nil
}

func (b *UserRepositoryBuilder) checkRequiredFields() {
	if b.userRepository.mongoRepo == nil {
		b.errors.AddError(ErrMongoRepoIsRequired)
	}
	if b.userRepository.logger == nil {
		b.errors.AddError(ErrLogPublisherIsRequired)
	}
	if b.userRepository.collection == "" {
		b.errors.AddError(ErrCollectionIsRequired)
	}
}
