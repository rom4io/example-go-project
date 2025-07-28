package userRepoTest

import (
	userRepo "example_project/adapter/repository"
	loggerFake "example_project/infrastructure/logger/test/fake"
	mongoDummy "example_project/infrastructure/mongo/test/testDouble/dummy"
	commonTesting "example_project/infrastructure/testing"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserRepoBuilderShould struct {
	suite.Suite
}

func TestUserRepoBuilderShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserRepoBuilderShould))
}

func (s *UserRepoBuilderShould) TestBuild_WithoutParams_ReturnError() {
	expectedErrors := []error{
		userRepo.ErrMongoRepoIsRequired,
		userRepo.ErrLogPublisherIsRequired,
		userRepo.ErrCollectionIsRequired,
	}

	user, err := userRepo.NewUserRepositoryBuilder().Build()
	assert.Nil(s.T(), user)
	commonTesting.AssertErrors(s.T(), err, expectedErrors)
}

func (s *UserRepoBuilderShould) TestBuild_ValidParams_ReturnUser() {
	user, err := userRepo.NewUserRepositoryBuilder().
		MongoRepository(mongoDummy.GetMongoRepository()).
		Logger(loggerFake.GetLogPublisher()).
		Collection("mytable").
		Build()

	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), user)
}
