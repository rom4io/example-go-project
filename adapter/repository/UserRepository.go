package userRepository

import (
	"context"
	userRepoModel "example_project/adapter/repository/model"
	userEntity "example_project/domain/entity/user"
	logInterface "example_project/infrastructure/logger/interface"
	mongoInterface "example_project/infrastructure/mongo/interface"
	mongoModel "example_project/infrastructure/mongo/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	indexUserID  = "uniqUserId"
	indexUserKey = "user_id"
)

type UserRepository struct {
	mongoRepo      mongoInterface.MongoRepository
	logger         logInterface.Logger
	collection     string
	errorProcessor *errorProcessor
}

func (r *UserRepository) InitRepository(ctx context.Context) error {
	index := &mongoModel.DBIndex{
		Collection: r.collection,
		Name:       indexUserID,
		Keys:       []string{indexUserKey},
		Type:       mongoModel.DBIndexAsc,
		Uniq:       true,
	}
	return r.mongoRepo.TryCreateIndex(ctx, index)
}

func (r *UserRepository) Save(ctx context.Context, user *userEntity.User) error {
	repoUser := userRepoModel.UserToModel(user)

	_, err := r.mongoRepo.Insert(ctx, r.collection, repoUser)
	if err != nil {
		return r.errorProcessor.LogAndReturnErrInsertUser(ctx, err)
	}

	return nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, userID *userEntity.UserID) (*userEntity.User, error) {
	find := bson.D{{"user_id", userID.String()}}

	repoUser := &userRepoModel.User{}
	err := r.mongoRepo.FindOne(ctx, r.collection, repoUser, find, options.FindOne())
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, r.errorProcessor.LogAndReturnErrUserNotFoundByID(ctx, userID)
		}

		return nil, r.errorProcessor.LogAndReturnErrFindUser(ctx, err)
	}

	user, err := userRepoModel.UserToEntity(repoUser)
	if err != nil {
		return nil, r.errorProcessor.LogAndReturnErrRestoreUser(ctx, repoUser.ID, err)
	}

	return user, nil
}
