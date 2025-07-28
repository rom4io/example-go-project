package mongoTestUtil

import (
	loggerFake "example_project/infrastructure/logger/test/fake"
	"fmt"

	commonMongo "example_project/infrastructure/mongo"
)

type MongoTestConfig struct {
	Host           string
	Port           string
	StandAloneMode bool
}

func (c *MongoTestConfig) MongoURI() string {
	return fmt.Sprintf("mongodb://%s:%s", c.Host, c.Port)
}

func NewMongoRepository(config *MongoTestConfig, dbName string) *commonMongo.MongoRepository {
	mongoDB, err := commonMongo.InitMongoDatabase(config.MongoURI(), dbName)
	if err != nil {
		panic(err)
	}

	mongoRepository, err := commonMongo.NewMongoRepositoryBuilder().
		MongoDB(mongoDB).
		Logger(loggerFake.GetLogPublisher()).
		StandAloneModeEnable(config.StandAloneMode).
		Build()
	if err != nil {
		panic(err)
	}

	return mongoRepository
}
