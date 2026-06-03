package logger

import (
	"log"
	"os"
	"sync"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

type Logger struct {
	mu       sync.Mutex
	level    Level
	debugLog *log.Logger
	infoLog  *log.Logger
	warnLog  *log.Logger
	errorLog *log.Logger
}

var (
	defaultLogger *Logger
	once          sync.Once
)

func Get() *Logger {
	once.Do(func() {
		defaultLogger = &Logger{
			level:    INFO,
			debugLog: log.New(os.Stdout, "[DEBUG] ", log.Ldate|log.Ltime|log.Lmsgprefix),
			infoLog:  log.New(os.Stdout, "[INFO] ", log.Ldate|log.Ltime|log.Lmsgprefix),
			warnLog:  log.New(os.Stdout, "[WARN] ", log.Ldate|log.Ltime|log.Lmsgprefix),
			errorLog: log.New(os.Stderr, "[ERROR] ", log.Ldate|log.Ltime|log.Lmsgprefix),
		}
	})
	return defaultLogger
}

func SetLevel(l Level) {
	Get().mu.Lock()
	defer Get().mu.Unlock()
	Get().level = l
}

func (l *Logger) log(level Level, msg string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if level < l.level {
		return
	}
	var logger *log.Logger
	switch level {
	case DEBUG:
		logger = l.debugLog
	case INFO:
		logger = l.infoLog
	case WARN:
		logger = l.warnLog
	case ERROR:
		logger = l.errorLog
	}
	if len(args) > 0 {
		logger.Printf(msg, args...)
	} else {
		logger.Print(msg)
	}
}

func Debug(msg string, args ...interface{}) {
	Get().log(DEBUG, msg, args...)
}

func Info(msg string, args ...interface{}) {
	Get().log(INFO, msg, args...)
}

func Warn(msg string, args ...interface{}) {
	Get().log(WARN, msg, args...)
}

func Error(msg string, args ...interface{}) {
	Get().log(ERROR, msg, args...)
}

func Fatal(msg string, args ...interface{}) {
	Get().log(ERROR, msg, args...)
	os.Exit(1)
}
