package tests_test

import (
	commonlogger "example_project/infrastructure/logger"
	models "example_project/infrastructure/logger/models"
	"fmt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"io"
	"os"
	"sync"
	"testing"
	"time"
)

type LoggerServiceTestSuite struct {
	suite.Suite
	service *commonlogger.LoggerService
	stopCh  chan struct{}
	logger1 *mockLogger
	logger2 *mockLogger
}

func TestLoggerServiceTestSuite(t *testing.T) {
	suite.Run(t, new(LoggerServiceTestSuite))
}

func (s *LoggerServiceTestSuite) SetupTest() {
	s.stopCh = make(chan struct{})
	s.service = commonlogger.NewLoggerService(s.stopCh)

	s.logger1 = NewMockLogger(0)
	s.logger2 = NewMockLogger(0)

	s.service.AddLogger("logger1", s.logger1)
	s.service.AddLogger("logger2", s.logger2)

	s.service.Start()
}

func (s *LoggerServiceTestSuite) TestBasicDelivery() {
	inCh := s.service.GetInputChan()
	inCh <- &models.LogData{Msg: "msg1"}
	inCh <- &models.LogData{Msg: "msg2"}

	time.Sleep(200 * time.Millisecond)

	msgs1 := s.logger1.GetMessages()
	msgs2 := s.logger2.GetMessages()

	assert.Len(s.T(), msgs1, 2)
	assert.Len(s.T(), msgs2, 2)
	messages := []string{msgs1[0].Msg, msgs1[1].Msg}
	assert.ElementsMatch(s.T(), []string{"msg1", "msg2"}, messages)
}

func (s *LoggerServiceTestSuite) TestRemoveLogger() {
	s.service.RemoveLogger("logger2")

	inCh := s.service.GetInputChan()
	inCh <- &models.LogData{Msg: "msg3"}
	time.Sleep(100 * time.Millisecond)

	msgs1 := s.logger1.GetMessages()
	msgs2 := s.logger2.GetMessages()

	assert.Len(s.T(), msgs1, 1)
	assert.Equal(s.T(), "msg3", msgs1[0].Msg)
	assert.Len(s.T(), msgs2, 0)
}

func (s *LoggerServiceTestSuite) TestTimeoutOnSlowLogger() {
	slowLogger := NewMockLogger(2 * time.Second)
	s.service.AddLogger("slowLogger", slowLogger)

	inCh := s.service.GetInputChan()

	origStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	inCh <- &models.LogData{Msg: "timeout_msg"}

	time.Sleep(300 * time.Millisecond)

	w.Close()
	os.Stdout = origStdout
	outBytes, _ := io.ReadAll(r)
	output := string(outBytes)

	assert.Contains(s.T(), output, "Failed to send log message to logger \"slowLogger\"")

	msgs1 := s.logger1.GetMessages()
	msgs2 := s.logger2.GetMessages()

	assert.Len(s.T(), msgs1, 1)
	assert.Equal(s.T(), "timeout_msg", msgs1[0].Msg)
	assert.Len(s.T(), msgs2, 1)
	assert.Equal(s.T(), "timeout_msg", msgs2[0].Msg)

}

func (s *LoggerServiceTestSuite) TestHighLoad() {
	inCh := s.service.GetInputChan()

	numMessages := 200
	for i := 1; i <= numMessages; i++ {
		inCh <- &models.LogData{Msg: "bulk_msg"}
	}

	time.Sleep(500 * time.Millisecond)

	msgs1 := s.logger1.GetMessages()
	msgs2 := s.logger2.GetMessages()

	assert.Len(s.T(), msgs1, numMessages)
	assert.Len(s.T(), msgs2, numMessages)

	for i := 1; i <= numMessages; i++ {
		assert.Equal(s.T(), "bulk_msg", msgs1[i-1].Msg)
		assert.Equal(s.T(), "bulk_msg", msgs2[i-1].Msg)
	}
}

func (s *LoggerServiceTestSuite) TestNoLoggers() {

	stopCh := make(chan struct{})
	service := commonlogger.NewLoggerService(stopCh)
	service.Start()

	inCh := service.GetInputChan()
	inCh <- &models.LogData{Msg: "no_logger_msg"}

	time.Sleep(100 * time.Millisecond)
}

func (s *LoggerServiceTestSuite) TestWorkerPoolFairness() {
	stopCh := make(chan struct{})
	service := commonlogger.NewLoggerService(stopCh)

	mockLogger := NewMockLogger(0)
	service.AddLogger("testLogger", mockLogger)

	service.Start()

	inCh := service.GetInputChan()
	numMessages := 50
	sentMessages := make([]string, 0, numMessages)
	for i := 0; i < numMessages; i++ {
		msg := fmt.Sprintf("msg_%d", i)
		sentMessages = append(sentMessages, msg)
		inCh <- &models.LogData{Msg: msg}
	}

	time.Sleep(300 * time.Millisecond)

	received := mockLogger.GetMessages()
	receivedMessages := make([]string, len(received))
	for i, m := range received {
		receivedMessages[i] = m.Msg
	}

	assert.Len(s.T(), receivedMessages, numMessages, "All messages should be processed")
	assert.ElementsMatch(s.T(), sentMessages, receivedMessages, "All sent messages should be received, ignoring order")
}

type mockLogger struct {
	mu       sync.Mutex
	messages []*models.LogData
	delay    time.Duration
}

func NewMockLogger(delay time.Duration) *mockLogger {
	return &mockLogger{delay: delay}
}

func (ml *mockLogger) SendMsg(data *models.LogData) {
	if ml.delay > 0 {
		time.Sleep(ml.delay)
	}
	ml.mu.Lock()
	defer ml.mu.Unlock()
	ml.messages = append(ml.messages, data)
}

func (ml *mockLogger) GetMessages() []*models.LogData {
	ml.mu.Lock()
	defer ml.mu.Unlock()
	cp := make([]*models.LogData, len(ml.messages))
	copy(cp, ml.messages)
	return cp
}
