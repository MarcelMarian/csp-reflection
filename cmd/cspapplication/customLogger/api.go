package customLogger

type LoggerLevel string

const (
	DebugLevel LoggerLevel = "debug"
	InfoLevel  LoggerLevel = "info"
	WarnLevel  LoggerLevel = "warn"
	ErrLevel   LoggerLevel = "error"
)

type OutputFormat string

const (
	JsonFormat OutputFormat = "json"
	TextFormat OutputFormat = "text"
)

type CustomLogger interface {
	// ConfigLogger sets the logging level and the output format for the logger.
	// It takes a LoggerLevel as first argument, which can be one of the following:
	// - DebugLevel: Logs debug messages.
	// - InfoLevel: Logs informational messages.
	// - WarnLevel: Logs warning messages.
	// - ErrLevel: Logs error messages.
	// It takes a OutputFormat as second argument, which can be one of the following:
	// - JsonFormat: Output is line-delimited JSON. For example: time=2022-11-08T15:28:26.000-05:00 level=info msg=hello
	// - TextFormat: Output is a sequence of key=value pairs. For example: {"time":"2022-11-08T15:28:26.000000000-05:00","level":"INFO","msg":"hello"}
	ConfigLogger(level LoggerLevel, outputFormat OutputFormat)

	// PrintLogf emits a log record with the current time and the given level and message.
	// It takes the "format" and "values" as arguments, which are handled in the manner of fmt.Sprintf() to create the message of the log.
	//
	// Examples:
	//	PrintLogf(LOG.WarnLevel, "my simple string")
	//	PrintLogf(LOG.InfoLevel, "my boolean result is: %v", false)
	//	PrintLogf(LOG.DebugLevel, "my variables are: ", variable-1, variable-2)
	// 	PrintLogf(LOG.ErrLevel, "my-string=\"%s\", my-int = %d, my-struct= %v, my-anyVal= %v", strVal, intVal, structVal anyVal)
	PrintLogf(level LoggerLevel, format string, values ...any)

	// PrintLogAttrs emits a log record with the current time and the given level and message.
	// It takes the "pairs" as an argument, which are a sequence of unlimited number of key/value pairs, where "key" is a string and "value" is loosely typed.
	// The "pairs" argument is handled to create the message of the log.
	//
	// If the message to be logged is a string, use the PrintLogMsg()
	//
	// Examples:
	//	PrintLogAttrs(LOG.InfoLevel, "My boolean result", false)
	//	PrintLogAttrs(LOG.DebugLevel, "My variable 1", variable-1, "My variable 2", variable-2)
	// 	PrintLogAttrs(LOG.ErrLevel, "my-string", strVal, "my-number", intVal, "my-struct", structVal, "my-anyVal", anyVal)
	PrintLogAttrs(level LoggerLevel, pairs ...any)

	// PrintLogMsg emits a log record with the current time and the given level and message.
	// It takes "msg" as an argument, which is used without any changes to create the message of the log.
	//
	// If the message to be logged include values of variables, use the PrintLogAttrs()
	//
	// Examples:
	//	PrintLogMsg(LOG.WarnLevel, "My simple string")
	//	PrintLogMsg(LOG.InfoLevel, "Transition state from my-initial-state")
	PrintLogMsg(level LoggerLevel, msg string)

	// PrintLog emits a log record with the current time and the given level and message.
	// It takes "msg" and "pairs" as arguments, which are used to create the message of the log.
	// The "msg" is an string which is used without any changes.
	// The "pairs" are a sequence of unlimited number of key/value pairs, where "key" is a string and "value" is loosely typed.
	//
	// This API is useful when the logs must be identified by a common element as their module and the "msg" argument is used as the identifier
	//
	// Examples:
	//	PrintLog(LOG.ErrLevel, "LUA", "My boolean result", false)
	//	PrintLog(LOG.DebugLevel, "GRPC", "My variable 1", variable-1, "My variable 2", variable-2)
	// 	PrintLog(LOG.InfoLevel, "CFG", "my-string", strVal, "my-number", intVal, "my-struct", structVal, "my-anyVal", anyVal)
	PrintLog(level LoggerLevel, msg string, pairs ...any) // Log message as first argument, and an unlimited number of loosely typed key/value pairs thereafter
}
