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

func Test_GetLogFiles(t *testing.T) {
	logger, err := New(WithFields("test"), WithRotation("test.log", 10, 5, 30, false))
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	logger.Info("This is an info message")
	logger.Debug("This is a debug message")
	logger.Error("This is an error message")

	logFiles, err := logger.GetFiles()
	if err != nil {
		t.Fatalf("Failed to get log files: %v", err)
	}

	if len(logFiles) == 0 {
		t.Fatalf("Expected at least one log file, got 0")
	}

	for _, logFile := range logFiles {
		t.Logf("Log file: %s, Content: %s", logFile.Name, string(logFile.Content))
	}
}
