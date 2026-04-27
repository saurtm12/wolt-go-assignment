package logging

import (
	"fmt"
	"os"

	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

const (
	// ISO8601 is timestamp format used by Logger.
	ISO8601 = "2006-01-02T15:04:05.000Z07:00"
)

// Logger is the interface for loggers.
type Logger interface {
	Debugf(string, ...interface{})
	Infof(string, ...interface{})
	Errorf(string, ...interface{})
	Fatalf(string, ...interface{})
}

type LogLevel string

const (
	appNameField string = "appName"
)
const (
	InfoLevel  = "info"
	DebugLevel = "debug"
	ErrorLevel = "error"
)

type LogFormat string

const (
	JsonFormat = "json"
	TxtFormat  = "txt"
)

type LoggerConfig struct {
	Level  LogLevel  `envconfig:"LOGGING_LEVEL" default:"info"`
	Format LogFormat `envconfig:"LOGGING_FORMAT" default:"json"`
}

func GetLoggerFromEnv(appName string) Logger {

	level, format, err := getLoggerConfig()

	if err != nil {
		// if there is some error in getting config, just use default:
		l := &logrus.Logger{
			Out:       os.Stderr,
			Formatter: &logrus.JSONFormatter{},
			Level:     logrus.InfoLevel,
		}
		appLogger := logger{
			entry: logrus.NewEntry(l).WithField(appNameField, appName),
		}
		appLogger.Errorf("Error parsing logger config: %s", err)
		return &appLogger
	}

	l := &logrus.Logger{
		Out:       os.Stderr,
		Formatter: format,
		Level:     level,
	}

	return &logger{
		entry: logrus.NewEntry(l).WithField(appNameField, appName),
	}
}

func getLoggerConfig() (level logrus.Level, format logrus.Formatter, err error) {
	conf := &LoggerConfig{}
	err = envconfig.Process("", conf)
	if err != nil {
		return
	}
	level, err = getLevel(conf.Level)
	if err != nil {
		return
	}
	format, err = getLogFormat(conf.Format)
	return
}

func getLevel(level LogLevel) (logrus.Level, error) {
	switch level {
	case InfoLevel, "": // default
		return logrus.InfoLevel, nil
	case DebugLevel:
		return logrus.DebugLevel, nil
	case ErrorLevel:
		return logrus.ErrorLevel, nil
	default:
		return logrus.InfoLevel, fmt.Errorf("invalid LOGGING_LEVEL '%s', specify as 'debug', 'info' or 'error'", level)
	}
}

func getLogFormat(format LogFormat) (logrus.Formatter, error) {
	switch format {
	case JsonFormat, "": // default
		return &logrus.JSONFormatter{
			DisableHTMLEscape: true,
			TimestampFormat:   ISO8601,
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyTime:  "timestamp",
				logrus.FieldKeyMsg:   "message",
				logrus.FieldKeyLevel: "level",
			},
		}, nil
	case TxtFormat:
		return &logrus.TextFormatter{}, nil
	default:
		return nil, fmt.Errorf("invalid LOGGING_FORMAT '%s', specify LOGGING_FORMAT as 'json' or 'txt'", format)
	}
}
