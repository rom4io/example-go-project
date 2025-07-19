package loggerMock

import (
	"context"
	logModels "example_project/infrastructure/logger/models"
)

type LoggerMock struct {
}

func (l *LoggerMock) Error(ctx context.Context, err error, options ...logModels.Option) {

}

func (l *LoggerMock) Errors(ctx context.Context, errs []error, options ...logModels.Option) {

}

func (l *LoggerMock) Info(ctx context.Context, message string, options ...logModels.Option) {

}

func (l *LoggerMock) Warning(ctx context.Context, message string, options ...logModels.Option) {

}

func (l *LoggerMock) Debug(ctx context.Context, message string, options ...logModels.Option) {

}

func NewLogPublisherMock() *LoggerMock {
	return &LoggerMock{}
}
