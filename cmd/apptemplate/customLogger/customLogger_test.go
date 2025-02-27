package customLogger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"testing"
)

type LogOutput struct {
	T   string `json:"t"`
	L   string `json:"l"`
	Msg string `json:"msg"`
}

func checkLogOutput(t *testing.T, got, want string) {
	t.Helper()

	var logOutput LogOutput
	err := json.Unmarshal([]byte(got), &logOutput)
	if err != nil {
		t.Errorf("Failed to unmarshal log output: %v", err)
	}
	//log.Print("checkLogOutput is: ", logOutput)
	if logOutput.Msg != want {
		t.Errorf("\nExpected log message to contain '%s'\nbut got '%s'", want, logOutput.Msg)
	}
}

func TestJsonLogger_ConfigLogger(t *testing.T) {

	newJSONLoggerHandler(os.Stdout)

	if got, want := customSlog.logLevel.Level(), slog.LevelInfo; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	customSlog.ConfigLogger(DebugLevel, JsonFormat)
	if got, want := customSlog.logLevel.Level(), slog.LevelDebug; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	customSlog.ConfigLogger(InfoLevel, JsonFormat)
	if got, want := customSlog.logLevel.Level(), slog.LevelInfo; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	customSlog.ConfigLogger(WarnLevel, JsonFormat)
	if got, want := customSlog.logLevel.Level(), slog.LevelWarn; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	customSlog.ConfigLogger(ErrLevel, JsonFormat)
	if got, want := customSlog.logLevel.Level(), slog.LevelError; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestJsonLogger_PrintLogf(t *testing.T) {
	var buf bytes.Buffer
	newJSONLoggerHandler(&buf)

	// Test 1 - Correct log
	customSlog.PrintLogf(InfoLevel, "value1 is %d, value2 is %v", 1, true)
	if buf.Len() == 0 {
		t.Errorf("Expected output to not be empty")
	}
	buf.Reset()

	// Test 2 - Invalid level
	customSlog.PrintLogf("level1", "value1 is %d, value2 is %v", 1, true)
	checkLogOutput(t, buf.String(), "Requested level \"level1\" is not allowed")
	buf.Reset()
}

func TestJsonLogger_PrintLogAttrs(t *testing.T) {
	var buf bytes.Buffer
	newJSONLoggerHandler(&buf)

	// Test 1 - Correct log
	customSlog.PrintLogAttrs(InfoLevel, "value1", 1, "value2", true)
	if buf.Len() == 0 {
		t.Errorf("Expected output to not be empty")
	}
	buf.Reset()

	// Test 2 - Invalid level
	customSlog.PrintLogAttrs("level1", "value1", 1, "value2", true)
	checkLogOutput(t, buf.String(), "Requested level \"level1\" is not allowed")
	buf.Reset()

	// Test 3 - Invalid number of attributes
	customSlog.PrintLogAttrs(InfoLevel, "value1", 1, true)
	checkLogOutput(t, buf.String(), "Number of attributes must be even")
	buf.Reset()

	// Test 3 - Invalid type of the key attributes
	customSlog.PrintLogAttrs(InfoLevel, "value1", 1, true, "value2")
	checkLogOutput(t, buf.String(), "Check key/value pairs: key must be a string type")
	buf.Reset()
}

func TestJsonLogger_PrintLogMsg(t *testing.T) {
	var buf bytes.Buffer
	newJSONLoggerHandler(&buf)

	// Test 1 - Correct log
	customSlog.PrintLogMsg(InfoLevel, "value1 is 1 and value2 is true")
	if buf.Len() == 0 {
		t.Errorf("Expected output to not be empty")
	}
	buf.Reset()

	// Test 2 - Invalid level
	customSlog.PrintLogMsg("level1", "value1 is 1 and value2 is true")
	checkLogOutput(t, buf.String(), "Requested level \"level1\" is not allowed")
	buf.Reset()
}

func TestJsonLogger_PrintLog(t *testing.T) {
	var buf bytes.Buffer
	newJSONLoggerHandler(&buf)

	// Test 1 - Correct log
	customSlog.PrintLog(InfoLevel, "TEST1", "value1", 1, "value2", true)
	if buf.Len() == 0 {
		t.Errorf("Expected output to not be empty")
	}
	buf.Reset()

	// Test 2 - Invalid level
	customSlog.PrintLog("level1", "TEST2", "value1", 1, "value2", true)
	checkLogOutput(t, buf.String(), "Requested level \"level1\" is not allowed")
	buf.Reset()

	// Test 3 - Invalid number of attributes
	customSlog.PrintLog(InfoLevel, "TEST3", "value1", 1, true)
	checkLogOutput(t, buf.String(), "Number of attributes must be even")
	buf.Reset()

	// Test 3 - Invalid type of the key attributes
	customSlog.PrintLog(InfoLevel, "TEST4", "value1", 1, true, "value2")
	checkLogOutput(t, buf.String(), "Check key/value pairs: key must be a string type")
	buf.Reset()
}
