package loggerFake

import (
	"context"
	logModels "example_project/infrastructure/logger/models"
	"fmt"
)

type LogPublisherFake struct{}

func GetLogPublisher() *LogPublisherFake {
	return &LogPublisherFake{}
}

func (m *LogPublisherFake) Error(ctx context.Context, err error, options ...logModels.Option) {
	_ = fmt.Sprintf("Error messages: %s", err)
}

func (m *LogPublisherFake) Errors(ctx context.Context, errs []error, options ...logModels.Option) {
	_ = fmt.Sprintf("Errors messages: %s", errs)
}

func (m *LogPublisherFake) Info(ctx context.Context, message string, options ...logModels.Option) {
	_ = fmt.Sprintf("Info messages: %s", message)
}

func (m *LogPublisherFake) Warning(ctx context.Context, message string, options ...logModels.Option) {
	_ = fmt.Sprintf("Warning messages: %s", message)
}

func (m *LogPublisherFake) Debug(ctx context.Context, message string, options ...logModels.Option) {
	_ = fmt.Sprintf("Debug messages: %s", message)
}
