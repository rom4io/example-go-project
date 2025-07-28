package userRepoTest

import (
	"context"
	userRepo "example_project/adapter/repository"
	logInterface "example_project/infrastructure/logger/interface"
	loggerFake "example_project/infrastructure/logger/test/fake"
	mongoInterface "example_project/infrastructure/mongo/interface"
	commonTestcontainer "example_project/infrastructure/testing/container"
	"example_project/test/domain/entity/entityStub"

	repositoryInterface "example_project/boundary/repository"
	userEntity "example_project/domain/entity/user"

	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const userCollection = "users"

type MongoContainerShould struct {
	suite.Suite

	mongoContainer *commonTestcontainer.MongoContainer
	mongoRepo      mongoInterface.MongoRepository

	LogPublisherFake logInterface.Logger
	UserRepo         repositoryInterface.UserRepository

	savedUser   *userEntity.User
	removedUser *userEntity.User
	ctx         context.Context
}

const DBName = "test_db"

func TestMongoContainerShould(t *testing.T) {
	testShould := &MongoContainerShould{
		mongoContainer: commonTestcontainer.NewMongoContainer(),
	}

	suite.Run(t, testShould)
}

func (s *MongoContainerShould) SetupSuite() {
	s.mongoContainer.SetupContainer()
}

func (s *MongoContainerShould) TearDownSuite() {
	s.mongoContainer.TerminateContainer()
}

func (s *MongoContainerShould) SetupTest() {
	s.ctx = context.Background()
	s.mongoRepo = s.mongoContainer.NewMongoRepository("DBName")
	s.LogPublisherFake = loggerFake.GetLogPublisher()

	userRepository, err := userRepo.NewUserRepositoryBuilder().
		MongoRepository(s.mongoRepo).
		Logger(s.LogPublisherFake).
		Collection(userCollection).
		Build()
	require.NoError(s.T(), err)

	err = userRepository.InitRepository(s.ctx)
	require.NoError(s.T(), err)

	s.UserRepo = userRepository
	s.prepareTestData()
}

func (s *MongoContainerShould) TearDownTest() {
	_, err := s.mongoRepo.DeleteMany(s.ctx, userCollection, bson.D{}, options.Delete())
	require.NoError(s.T(), err)
}

func (s *MongoContainerShould) prepareTestData() {
	s.savedUser = entityStub.GetFullCompletedUser()
	err := s.UserRepo.Save(s.ctx, s.savedUser)
	require.NoError(s.T(), err)

	s.removedUser = entityStub.GetFullCompletedUser()
	err = s.UserRepo.Save(s.ctx, s.removedUser)
	require.NoError(s.T(), err)
	_, err = s.mongoRepo.DeleteOne(s.ctx, userCollection, bson.M{"user_id": s.removedUser.ID().String()}, options.Delete())
	require.NoError(s.T(), err)
}

func (s *MongoContainerShould) assertUser(expectedUser *userEntity.User, userFromDB *userEntity.User) {
	require.NotNil(s.T(), userFromDB)

	emails, exists := expectedUser.Emails()
	require.True(s.T(), exists)
	emailsFromDB, exists := userFromDB.Emails()
	require.True(s.T(), exists)
	assert.EqualValues(s.T(), emails.ActivatedEmail(), emailsFromDB.ActivatedEmail())
	assert.EqualValues(s.T(), emails.NonActivatedEmail(), emailsFromDB.NonActivatedEmail())
	assert.EqualValues(s.T(), expectedUser.ID(), userFromDB.ID())
	assert.EqualValues(s.T(), expectedUser.Profile().FirstName(), userFromDB.Profile().FirstName())
	assert.EqualValues(s.T(), expectedUser.Profile().LastName(), userFromDB.Profile().LastName())
	assert.EqualValues(s.T(), expectedUser.Profile().Patronymic(), userFromDB.Profile().Patronymic())
	assert.EqualValues(s.T(), expectedUser.Profile().FullName(), userFromDB.Profile().FullName())
	assert.EqualValues(s.T(), expectedUser.Role(), userFromDB.Role())
	assert.EqualValues(s.T(), expectedUser.CreatedAt().UnixNano(), userFromDB.CreatedAt().UnixNano())
}
