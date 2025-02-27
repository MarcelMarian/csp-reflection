package customLogger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	// runtime.Caller(skip) used by replacer()
	// The argument skip is the number of stack frames to ascend, with 0 identifying the caller of Caller
	skipValue = 7

	groupKeyLog = "Log"
	groupKeyMsg = "msg"

	timeKey   = "time"
	levelKey  = "level"
	sourceKey = "src"
	sourceVal = "%s(),%s:%d"
)

var (
	levelMap = map[LoggerLevel]slog.Level{
		DebugLevel: slog.LevelDebug,
		InfoLevel:  slog.LevelInfo,
		WarnLevel:  slog.LevelWarn,
		ErrLevel:   slog.LevelError,
	}
	currentLogLevel slog.Level

	levelNames = map[slog.Level]string{
		slog.LevelDebug: "debug",
		slog.LevelInfo:  "info",
		slog.LevelWarn:  "warning",
		slog.LevelError: "error",
	}
)

type CustomSlog struct {
	logger       *slog.Logger
	logLevel     *slog.LevelVar
	opts         *slog.HandlerOptions
	outputLog    io.Writer
	outputFormat string
}

var customSlog *CustomSlog

func GetCustomSlogger(w io.Writer) CustomLogger {
	// Make the json handler as default
	if customSlog == nil {
		newJSONLoggerHandler(w)
	} else if customSlog.outputLog != w {
		newJSONLoggerHandler(w)
	}
	return customSlog
}

func newJSONLoggerHandler(w io.Writer) {

	customSlog = &CustomSlog{}

	customSlog.logLevel = &slog.LevelVar{} // INFO
	customSlog.opts = &slog.HandlerOptions{
		Level:       customSlog.logLevel,
		ReplaceAttr: replacer,
	}
	customSlog.outputLog = w

	handler := slog.NewJSONHandler(customSlog.outputLog, customSlog.opts)
	customSlog.logger = slog.New(handler)
	customSlog.outputFormat = string(JsonFormat)
}

func (slogger *CustomSlog) ConfigLogger(level LoggerLevel, outputFormat OutputFormat) {
	if slogger.logLevel != nil && slogger.opts != nil {
		if isValidLevel(level) {
			switch level {
			case DebugLevel:
				slogger.logLevel.Set(slog.LevelDebug)
				slogger.opts.Level = slogger.logLevel
				slogger.opts.AddSource = true
			case ErrLevel:
				slogger.logLevel.Set(slog.LevelError)
				slogger.opts.Level = slogger.logLevel
				slogger.opts.AddSource = false
			case WarnLevel:
				slogger.logLevel.Set(slog.LevelWarn)
				slogger.opts.Level = slogger.logLevel
				slogger.opts.AddSource = false
			case InfoLevel:
				slogger.logLevel.Set(slog.LevelInfo)
				slogger.opts.Level = slogger.logLevel
				slogger.opts.AddSource = false
			}

			outputFormatValid := JsonFormat
			if isValidOutputFormat(outputFormat) {
				outputFormatValid = outputFormat
			}

			if outputFormatValid == JsonFormat {
				handler := slog.NewJSONHandler(slogger.outputLog, slogger.opts)
				slogger.logger = slog.New(handler)
			} else {
				textHandler := slog.NewTextHandler(slogger.outputLog, slogger.opts)
				slogger.logger = slog.New(textHandler)
			}
			customSlog.outputFormat = string(outputFormatValid)
		}
	}
}

func (slogger *CustomSlog) PrintLogf(level LoggerLevel, format string, values ...any) {
	var msg string

	if slogger.logger != nil && isValidLevel(level) {
		// Check level value
		logLevel, found := levelMap[level]
		if !found {
			logLevel = slog.LevelInfo // default level
		}

		if len(values) > 0 {
			msg = fmt.Sprintf(format, values...)
		} else {
			msg = format
		}

		// Emit a log record
		slogger.logger.LogAttrs(
			context.Background(), //context
			logLevel,             // level
			msg,                  // message
		)
	}
}

func (slogger *CustomSlog) PrintLogAttrs(level LoggerLevel, attrs ...any) {

	if slogger.logger != nil && isValidLevel(level) {
		// Check level value
		logLevel, found := levelMap[level]
		if !found {
			logLevel = slog.LevelInfo // default level
		}

		if checkAttrs(attrs...) {
			// Emit a log record
			if slogger.outputFormat == string(TextFormat) {
				slogger.logger.LogAttrs(
					context.Background(), //context
					logLevel,             // level
					groupKeyLog,          // message
					slog.Group(groupKeyLog,
						attrs...),
				)
			} else {
				slogger.logger.LogAttrs(
					context.Background(), //context
					logLevel,             // level
					"",                   // message
					slog.Group(groupKeyMsg,
						attrs...),
				)
			}
		}
	}
}

func (slogger *CustomSlog) PrintLogMsg(level LoggerLevel, msg string) {

	if slogger.logger != nil && isValidLevel(level) {
		// Check level value
		logLevel, found := levelMap[level]
		if !found {
			logLevel = slog.LevelInfo // default level
		}

		// Emit a log record
		slogger.logger.LogAttrs(
			context.Background(), //context
			logLevel,             // level
			msg,                  // message
		)
	}
}

func (slogger *CustomSlog) PrintLog(level LoggerLevel, msg string, attrs ...any) {

	if slogger.logger != nil && isValidLevel(level) {
		// Check level value
		logLevel, found := levelMap[level]
		if !found {
			logLevel = slog.LevelInfo // default level
		}

		if checkAttrs(attrs...) {
			// Emit a log record
			slogger.logger.LogAttrs(
				context.Background(), //context
				logLevel,             // level
				msg,                  // message
				slog.Group(groupKeyLog,
					attrs...),
			)
		}
	}
}

func replacer(groups []string, a slog.Attr) slog.Attr {

	switch a.Key {
	case slog.TimeKey:
		timeVal := a.Value.Any().(time.Time)
		timeStr := timeVal.Format(time.RFC3339Nano)
		return slog.Attr{Key: timeKey, Value: slog.StringValue(timeStr)}

	case slog.LevelKey:
		currentLogLevel = a.Value.Any().(slog.Level)
		levelStr, found := levelNames[currentLogLevel]
		if !found {
			levelStr = currentLogLevel.String()
		}
		return slog.Attr{Key: levelKey, Value: slog.StringValue(levelStr)}

	case slog.SourceKey:
		if currentLogLevel != slog.LevelDebug {
			return slog.Attr{}
		} else {
			counter, file, line, ok := runtime.Caller(skipValue) // Adjust the depth as needed
			valueStr := ""
			if ok {
				functionName := strings.Split(runtime.FuncForPC(counter).Name(), ".")
				if len(functionName) > 0 {
					valueStr = fmt.Sprintf(sourceVal, functionName[len(functionName)-1], filepath.Base(file), line)
					return slog.Attr{Key: sourceKey, Value: slog.StringValue(valueStr)}
				}
			}
			source := a.Value.Any().(*slog.Source)
			valueStr = fmt.Sprintf(sourceVal, source.Function, filepath.Base(source.File), source.Line)
			return slog.Attr{Key: sourceKey, Value: slog.StringValue(valueStr)}
		}
	case slog.MessageKey:
		msgStr := a.Value.Any().(string)
		if msgStr == "" {
			return slog.Attr{}
		}
	}
	return a
}

func isValidLevel(level LoggerLevel) bool {
	switch level {
	case DebugLevel, InfoLevel, WarnLevel, ErrLevel:
		return true
	default:
		if customSlog.logger != nil {
			// Emit a log record
			customSlog.logger.LogAttrs(
				context.Background(),
				slog.LevelInfo,
				fmt.Sprintf("Requested level %q is not allowed", level),
			)
		}
		return false
	}
}

func isValidOutputFormat(format OutputFormat) bool {
	switch format {
	case JsonFormat, TextFormat:
		return true
	default:
		if customSlog.logger != nil {
			// Emit a log record
			customSlog.logger.LogAttrs(
				context.Background(),
				slog.LevelInfo,
				fmt.Sprintf("Requested output format %q is not allowed", format),
			)
		}
		return false
	}
}

func checkAttrs(attrs ...any) bool {
	// Check length of attrs is even
	if len(attrs)&1 != 0 {
		//Emit a log record
		customSlog.logger.LogAttrs(
			context.Background(),
			slog.LevelInfo,
			"Number of attributes must be even",
		)
		return false
	} else {
		// Check key/value pairs: key must be a string type
		var errFlag = false
		for idx, value := range attrs {
			if idx&1 == 0 { // idx starts at 0
				//log.Printf("idx: %d value: %v", idx, value)
				if _, ok := value.(string); !ok {
					errFlag = true
					break
				}
			}
		}
		if errFlag {
			// Emit a log record
			customSlog.logger.LogAttrs(
				context.Background(),
				slog.LevelInfo,
				"Check key/value pairs: key must be a string type",
			)
			return false
		}
	}
	return true
}
