package userRepository

import (
	"context"
	userRepoModel "example_project/adapter/repository/model"
	userEntity "example_project/domain/entity/user"
	logInterface "example_project/infrastructure/logger/interface"
	mongoInterface "example_project/infrastructure/mongo/interface"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	userIDField = "user_id"
)

type UserEventDrivenRepository struct {
	mongoRepo      mongoInterface.MongoRepository
	logger         logInterface.Logger
	collection     string
	errorProcessor *errorProcessor
}

func (r *UserEventDrivenRepository) GetUserByID(ctx context.Context, userID *userEntity.UserID) (*userEntity.User, error) {
	find := bson.D{{userIDField, userID.String()}}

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
