package klogx

import "testing"

func Test_Logger(t *testing.T) {
	logger, err := New(WithFields("test"), WithRotation("test.log", 10, 5, 30, true))
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	logger.Info("This is an info message")
	logger.Debug("This is a debug message")
	logger.Error("This is an error message")

	logger2 := logger.AddFields("test2")
	logger2.Info("This is an info message with additional fields")
	logger3 := logger2.AddFields("test3")
	logger3.Info("This is an info message with additional fields")
	logger.Info("This is an info message with additional fields")
}
