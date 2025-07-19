package loggerInterface

import (
	logModels "example_project/infrastructure/logger/models"
)

type LogPublisher interface {
	SendMsg(data *logModels.LogData)
}
