package klogx

import (
	"io"
	"os"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Logger is a wrapper around zap.Logger that provides additional functionality.
type Logger struct {
	l            *zap.Logger
	filename     string
	isCompressed bool
	mu           *sync.Mutex
}

// Option is a function that configures a Logger.
type Option interface {
	apply(*Logger)
}

type optionFunc func(*Logger)

func (f optionFunc) apply(log *Logger) {
	f(log)
}

func WithCallerSkip(skip int) Option {
	return optionFunc(func(log *Logger) {
		log.l = log.l.WithOptions(zap.AddCallerSkip(skip))
	})
}

// WithFields adds fields to the Logger.
func WithFields(fields ...string) Option {
	return optionFunc(func(log *Logger) {
		l := log.l
		for _, field := range fields {
			l = l.Named(field)
		}
		log.l = l
	})
}

type lockedWriter struct {
	writer io.Writer
	mu     *sync.Mutex
}

func (lw *lockedWriter) Write(p []byte) (n int, err error) {
	lw.mu.Lock()
	defer lw.mu.Unlock()
	return lw.writer.Write(p)
}

// WithRotation configures log rotation for the Logger.
func WithRotation(
	filename string,
	maxSize, maxBackups, maxAge int,
	compress bool,
) Option {
	return optionFunc(func(log *Logger) {
		rotator := &lumberjack.Logger{
			Filename:   filename,
			MaxSize:    maxSize,
			MaxBackups: maxBackups,
			MaxAge:     maxAge,
			Compress:   compress,
		}
		log.filename = filename
		log.isCompressed = compress
		log.mu = &sync.Mutex{}

		fileCore := newCores(zapcore.AddSync(&lockedWriter{
			writer: rotator,
			mu:     log.mu,
		}))

		log.l = log.l.WithOptions(
			zap.WrapCore(func(core zapcore.Core) zapcore.Core {
				return zapcore.NewTee(core, fileCore)
			}),
		)
	})
}

func newCores(ws zapcore.WriteSyncer) zapcore.Core {
	debugOnly := zap.LevelEnablerFunc(func(level zapcore.Level) bool {
		return level == zapcore.DebugLevel
	})

	debugCore := zapcore.NewCore(
		newSimpleEncoder(true),
		ws,
		debugOnly,
	)

	normalCore := zapcore.NewCore(
		newSimpleEncoder(false),
		ws,
		zapcore.InfoLevel,
	)

	return zapcore.NewTee(debugCore, normalCore)
}

func newDefaultLogger() (*Logger, error) {
	consoleSync := zapcore.Lock(os.Stdout)

	core := newCores(consoleSync)

	zapLogger := zap.New(
		core,
		zap.AddCaller(),
		zap.AddCallerSkip(1),
		zap.AddStacktrace(zap.DebugLevel),
	)

	return &Logger{l: zapLogger}, nil
}

// // custom logger encoder
func newSimpleEncoder(debug bool) zapcore.Encoder {
	config := zapcore.EncoderConfig{
		TimeKey:    "time",
		LevelKey:   "level",
		MessageKey: "message",
		CallerKey:  "caller",
		NameKey:    "name",

		EncodeTime: func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendString(t.Format("2006-01-02 15:04:05"))
		},

		EncodeLevel: func(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
			switch level {
			case zapcore.DebugLevel:
				enc.AppendString("[DEBUG]")
			case zapcore.InfoLevel:
				enc.AppendString("[INFO]")
			case zapcore.WarnLevel:
				enc.AppendString("[WARN]")
			case zapcore.ErrorLevel:
				enc.AppendString("[ERROR]")
			case zapcore.DPanicLevel:
				enc.AppendString("[DPANIC]")
			case zapcore.PanicLevel:
				enc.AppendString("[PANIC]")
			case zapcore.FatalLevel:
				enc.AppendString("[FATAL]")
			default:
				enc.AppendString("[" + level.String() + "]")
			}
		},

		EncodeName: func(name string, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendString("[" + name + "]")
		},
		EncodeCaller: zapcore.ShortCallerEncoder,
	}

	if debug {
		config.EncodeCaller = zapcore.FullCallerEncoder
		config.FunctionKey = "function"
		config.StacktraceKey = "stacktrace"
	}

	return zapcore.NewConsoleEncoder(config)
}

// New creates a new Logger with the provided options.
//
// Without any options, the log format will be console as down below:
//
// 2023-01-01 12:00:00 [INFO] main/main.go:10 [main] This is an info message
//
// 2023-01-01 12:00:00 [DEBUG] main/main.go:11 [main] This is a debug message
//
// 2023-01-01 12:00:00 [ERROR] /home/user/project/main.go:12 [main] This is an error message
func New(options ...Option) (*Logger, error) {
	l, err := newDefaultLogger()
	if err != nil {
		return nil, err
	}
	for _, opt := range options {
		opt.apply(l)
	}

	return l, nil
}

// Debug logs a message at DebugLevel.
//
// Debug-level logs are including detailed information, such as full-caller information, function name, and line number. These logs are typically used for debugging purposes and may contain sensitive information. Debug-level logs are usually disabled in production environments to reduce log volume and improve performance.
func (l *Logger) Debug(msg string) {
	l.l.Debug(msg)
}

// Info logs a message at InfoLevel. The message includes any fields passed at the log site, as well as any fields accumulated on the logger.
func (l *Logger) Info(msg string) {
	l.l.Info(msg)
}

// Warn logs a message at WarnLevel. The message includes any fields passed at the log site, as well as any fields accumulated on the logger.
func (l *Logger) Warn(msg string) {
	l.l.Warn(msg)
}

// Error logs a message at ErrorLevel. The message includes any fields passed at the log site, as well as any fields accumulated on the logger.
func (l *Logger) Error(msg string) {
	l.l.Error(msg)
}

// DPanic logs a message at DPanicLevel. The message includes any fields passed at the log site, as well as any fields accumulated on the logger.
func (l *Logger) DPanic(msg string) {
	l.l.DPanic(msg)
}

// Panic logs a message at PanicLevel. The message includes any fields passed at the log site, as well as any fields accumulated on the logger.
func (l *Logger) Panic(msg string) {
	l.l.Panic(msg)
}

// Fatal logs a message at FatalLevel. The message includes any fields passed at the log site, as well as any fields accumulated on the logger. The logger then calls os.Exit(1).
func (l *Logger) Fatal(msg string) {
	l.l.Fatal(msg)
}

// AddFields returns a new Logger with the provided fields added to the existing fields.
func (l *Logger) AddFields(fields ...string) *Logger {
	l2 := l.l
	for _, field := range fields {
		l2 = l2.Named(field)
	}
	return &Logger{l: l2, filename: l.filename, isCompressed: l.isCompressed, mu: l.mu}
}
