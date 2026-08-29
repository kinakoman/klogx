# klogx

`klogx` is a lightweight logging package for Go built on top of [`zap`](https://github.com/uber-go/zap).

It provides a simple logging API with console output by default, optional file rotation via `lumberjack`, named fields, caller information, and enhanced debug output.

## Features

- Simple logging API
- Console output by default
- Optional rotating log files
- Multiple logger names / fields
- Short caller information for normal logs
- Detailed caller information for debug logs
- Stack traces for debug-level and higher logs
- Log rotation powered by `lumberjack`
- Built on top of `zap`

## Installing

```bash
go get github.com/kinakoman/klogx/v2@latest
```

## Usage

Import the package:

```go
import "github.com/kinakoman/klogx"
```

### Basic logging

Create a logger with `New()`:

```go
log, err := klogx.New()
if err != nil {
    panic(err)
}

log.Debug("debug message")
log.Info("starting application")
log.Warn("something to watch")
log.Error("an error occurred")
```

The logger also supports:

```go
log.DPanic("dpanic message")
log.Panic("panic message")
log.Fatal("fatal message")
```

`Panic` will panic after logging the message.

`Fatal` will terminate the process with `os.Exit(1)` after logging the message.

## Log format

Normal logs use a compact console format with timestamps, log levels, caller information, and logger names.

Example:

```text
2026-01-01 12:00:00 [INFO] main/main.go:10 [main] starting application
2026-01-01 12:00:00 [WARN] main/main.go:11 [main] something to watch
2026-01-01 12:00:00 [ERROR] main/main.go:12 [main] an error occurred
```

Debug logs include more detailed caller information intended for development and debugging.

```text
2026-01-01 12:00:00 [DEBUG] /home/user/project/main.go:10 [main] debug message
```

## Logger names

Use `WithFields` when creating a logger to add one or more logger names.

```go
log, err := klogx.New(
    klogx.WithFields("api"),
)
if err != nil {
    panic(err)
}

log.Info("server started")
```

Multiple fields can be specified:

```go
log, err := klogx.New(
    klogx.WithFields("api", "user"),
)
```

Internally, fields are added using `zap.Logger.Named`.

For example:

```text
[api.user]
```

## Adding fields to an existing logger

`AddFields` creates a new `Logger` based on the existing logger without modifying the original logger.

```go
log, err := klogx.New()
if err != nil {
    panic(err)
}

apiLog := log.AddFields("api")
userLog := apiLog.AddFields("user")

log.Info("application started")
apiLog.Info("API started")
userLog.Info("user request")
```

This makes it convenient to create component-specific loggers from a shared base logger.

```go
dbLog := log.AddFields("database")
httpLog := log.AddFields("http")
workerLog := log.AddFields("worker")
```

## Log rotation

Use `WithRotation` to write logs to a rotating log file in addition to stdout.

```go
log, err := klogx.New(
    klogx.WithRotation(
        "logs/app.log",
        10,   // MaxSize (MB)
        3,    // MaxBackups
        30,   // MaxAge (days)
        true, // Compress
    ),
)
if err != nil {
    panic(err)
}

log.Info("starting application")
```

`WithRotation` uses `lumberjack` internally.

The arguments are:

```go
klogx.WithRotation(
    filename,
    maxSize,
    maxBackups,
    maxAge,
    compress,
)
```

| Argument     | Type     | Description                                      |
| ------------ | -------- | ------------------------------------------------ |
| `filename`   | `string` | Path to the log file                             |
| `maxSize`    | `int`    | Maximum size of a log file in MB before rotation |
| `maxBackups` | `int`    | Maximum number of old log files to retain        |
| `maxAge`     | `int`    | Maximum number of days to retain old log files   |
| `compress`   | `bool`   | Whether rotated log files should be compressed   |

Logs continue to be written to stdout when rotation is enabled.

## Combining options

Options can be combined when creating the logger.

```go
log, err := klogx.New(
    klogx.WithFields("api"),
    klogx.WithRotation(
        "logs/app.log",
        10,
        3,
        30,
        true,
    ),
)
if err != nil {
    panic(err)
}

log.Info("API server started")
```

Additional child loggers can then be created:

```go
requestLog := log.AddFields("request")
requestLog.Info("request received")
```

## Debug logging

Debug logs use a dedicated encoder with more detailed information than normal logs.

The debug encoder includes:

- Full caller information
- Function information
- Stack trace configuration

This is useful during development when more context is needed to locate the source of a log message.

Normal `Info`, `Warn`, `Error`, and higher-level logs use the compact encoder.

## API

### `New`

```go
func New(options ...Option) (*Logger, error)
```

Creates a new logger.

Without options:

```go
log, err := klogx.New()
```

With options:

```go
log, err := klogx.New(
    klogx.WithFields("service"),
    klogx.WithRotation(
        "logs/service.log",
        10,
        3,
        30,
        true,
    ),
)
```

### `WithFields`

```go
func WithFields(fields ...string) Option
```

Adds names to the logger using `zap.Logger.Named`.

```go
klogx.WithFields("api", "handler")
```

### `WithRotation`

```go
func WithRotation(
    filename string,
    maxSize int,
    maxBackups int,
    maxAge int,
    compress bool,
) Option
```

Adds rotating file output to the logger.

### `AddFields`

```go
func (l *Logger) AddFields(fields ...string) *Logger
```

Returns a new logger with additional names while leaving the original logger unchanged.

```go
child := log.AddFields("worker")
child.Info("worker started")
```

### Logging methods

```go
func (l *Logger) Debug(msg string)
func (l *Logger) Info(msg string)
func (l *Logger) Warn(msg string)
func (l *Logger) Error(msg string)
func (l *Logger) DPanic(msg string)
func (l *Logger) Panic(msg string)
func (l *Logger) Fatal(msg string)
```

## Dependencies

- `go.uber.org/zap`
- `gopkg.in/natefinch/lumberjack.v2`

## License

MIT License © 2026 kinakoman
