package mongoMock

import (
	"context"

	commonMongo "example_project/infrastructure/mongo/model"
	commonMock "example_project/infrastructure/testing/mock"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoRepositoryMock struct {
	*commonMock.BaseMock
}

func GetMongoRepository() *MongoRepositoryMock {
	return &MongoRepositoryMock{
		BaseMock: commonMock.NewBaseMock(),
	}
}

func (m *MongoRepositoryMock) Insert(ctx context.Context, collectionName string, data interface{}) (string, error) {
	result, err := m.ProcessMethod("Save", collectionName, data)
	if err != nil {
		return "", err
	}

	if result != nil {
		id, ok := result.(string)
		if !ok {
			return "", commonMock.ErrCannotCastResult
		}

		return id, nil
	}

	return "", err
}

func (m *MongoRepositoryMock) InsertMany(ctx context.Context, collectionName string, data []interface{}) ([]string, error) {
	result, err := m.ProcessMethod("InsertMany", collectionName, data)
	if err != nil {
		return nil, err
	}

	if result != nil {
		ids, ok := result.([]string)
		if !ok {
			return nil, commonMock.ErrCannotCastResult
		}

		return ids, nil
	}

	return nil, err
}

func (m *MongoRepositoryMock) FindOneAndUpdate(ctx context.Context, collectionName string, resultModel, filter, updateData interface{}, opt *options.FindOneAndUpdateOptions) error {
	_, err := m.ProcessMethod("FindOneAndUpdate", collectionName, resultModel, filter, updateData, opt)
	return err
}

func (m *MongoRepositoryMock) ReplaceOne(ctx context.Context, collectionName string, filter, data interface{}, opts ...*options.ReplaceOptions) error {
	_, err := m.ProcessMethod("ReplaceOne", collectionName, filter, data)
	return err
}

func (m *MongoRepositoryMock) UpdateOne(ctx context.Context, collectionName string, filter, data interface{}, opts ...*options.UpdateOptions) (int64, error) {
	result, err := m.ProcessMethod("UpdateOne", collectionName, filter, data, opts)
	if err != nil {
		return 0, err
	}

	if result != nil {
		count, ok := result.(int64)
		if !ok {
			return 0, commonMock.ErrCannotCastResult
		}

		return count, nil
	}

	return 0, err
}

func (m *MongoRepositoryMock) UpdateMany(
	ctx context.Context,
	collectionName string,
	filter interface{},
	data interface{},
	opts ...*options.UpdateOptions,
) (int64, error) {
	result, err := m.ProcessMethod("UpdateMany", collectionName, filter, data, opts)
	if err != nil {
		return 0, err
	}

	if result != nil {
		count, ok := result.(int64)
		if !ok {
			return 0, commonMock.ErrCannotCastResult
		}

		return count, nil
	}

	return 0, err
}

func (m *MongoRepositoryMock) Find(ctx context.Context, collectionName string, results, find interface{}, opt *options.FindOptions) error {
	_, err := m.ProcessMethod("Find", collectionName, results, find, opt)
	return err
}

func (m *MongoRepositoryMock) FindOne(ctx context.Context, collectionName string, resultModel, findQuery interface{}, findOptions *options.FindOneOptions) error {
	_, err := m.ProcessMethod("FindOne", collectionName, resultModel, findQuery, findOptions)
	return err
}

func (m *MongoRepositoryMock) DeleteOne(ctx context.Context, collectionName string, filter interface{}, opt *options.DeleteOptions) (*mongo.DeleteResult, error) {
	result, err := m.ProcessMethod("DeleteOne", collectionName, filter, opt)
	if err != nil {
		return nil, err
	}

	if result != nil {
		deleteResult, ok := result.(*mongo.DeleteResult)
		if !ok {
			return nil, commonMock.ErrCannotCastResult
		}

		return deleteResult, nil
	}

	return nil, err
}

func (m *MongoRepositoryMock) DeleteMany(ctx context.Context, collectionName string, filter interface{}, opt *options.DeleteOptions) (*mongo.DeleteResult, error) {
	result, err := m.ProcessMethod("DeleteMany", collectionName, filter, opt)
	if err != nil {
		return nil, err
	}

	if result != nil {
		deleteResult, ok := result.(*mongo.DeleteResult)
		if !ok {
			return nil, commonMock.ErrCannotCastResult
		}

		return deleteResult, nil
	}

	return nil, err
}

func (m *MongoRepositoryMock) Count(ctx context.Context, collectionName string, find interface{}, opt *options.CountOptions) (int64, error) {
	result, err := m.ProcessMethod("Count", collectionName, find, opt)
	if err != nil {
		return 0, err
	}

	if result != nil {
		count, ok := result.(int64)
		if !ok {
			return 0, commonMock.ErrCannotCastResult
		}

		return count, nil
	}

	return 0, err
}

func (m *MongoRepositoryMock) Aggregate(ctx context.Context, collectionName string, pipe mongo.Pipeline) (*mongo.Cursor, error) {
	result, err := m.ProcessMethod("Aggregate", collectionName, pipe)
	if err != nil {
		return nil, err
	}

	if result != nil {
		cursor, ok := result.(*mongo.Cursor)
		if !ok {
			return nil, commonMock.ErrCannotCastResult
		}

		return cursor, nil
	}

	return nil, err
}

func (m *MongoRepositoryMock) CreateIndex(ctx context.Context, index *commonMongo.DBIndex) (string, error) {
	result, err := m.ProcessMethod("CreateIndex", index)
	if err != nil {
		return "", err
	}

	if result != nil {
		indexName, ok := result.(string)
		if !ok {
			return "", commonMock.ErrCannotCastResult
		}

		return indexName, nil
	}

	return "", err
}

func (m *MongoRepositoryMock) TryCreateIndex(ctx context.Context, index *commonMongo.DBIndex) error {
	_, err := m.ProcessMethod("TryCreateIndex", index)
	return err
}

func (m *MongoRepositoryMock) CollectionIndexes(ctx context.Context, collection string) (map[string]*commonMongo.DBIndex, error) {
	result, err := m.ProcessMethod("CollectionIndexes", collection)
	if err != nil {
		return nil, err
	}

	if result != nil {
		indexes, ok := result.(map[string]*commonMongo.DBIndex)
		if !ok {
			return nil, commonMock.ErrCannotCastResult
		}

		return indexes, nil
	}

	return nil, err
}
