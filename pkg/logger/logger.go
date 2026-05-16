package logger

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
	FATAL
)

type Logger struct {
	level  Level
	format string
}

type LogEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

var defaultLogger *Logger

func Init(levelStr, format string) {
	level := parseLevel(levelStr)
	defaultLogger = &Logger{
		level:  level,
		format: format,
	}
}

func parseLevel(levelStr string) Level {
	switch levelStr {
	case "debug":
		return DEBUG
	case "info":
		return INFO
	case "warn":
		return WARN
	case "error":
		return ERROR
	case "fatal":
		return FATAL
	default:
		return INFO
	}
}

func (l Level) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

func (l *Logger) log(level Level, message string, data map[string]interface{}) {
	if level < l.level {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     level.String(),
		Message:   message,
		Data:      data,
	}

	if l.format == "json" {
		jsonData, _ := json.Marshal(entry)
		fmt.Println(string(jsonData))
	} else {
		dataStr := ""
		if len(data) > 0 {
			jsonData, _ := json.Marshal(data)
			dataStr = fmt.Sprintf(" | data=%s", string(jsonData))
		}
		fmt.Printf("[%s] %s: %s%s\n", entry.Timestamp, entry.Level, entry.Message, dataStr)
	}

	if level == FATAL {
		os.Exit(1)
	}
}

func Debug(message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	if defaultLogger != nil {
		defaultLogger.log(DEBUG, message, d)
	} else {
		log.Println("DEBUG:", message)
	}
}

func Info(message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	if defaultLogger != nil {
		defaultLogger.log(INFO, message, d)
	} else {
		log.Println("INFO:", message)
	}
}

func Warn(message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	if defaultLogger != nil {
		defaultLogger.log(WARN, message, d)
	} else {
		log.Println("WARN:", message)
	}
}

func Error(message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	if defaultLogger != nil {
		defaultLogger.log(ERROR, message, d)
	} else {
		log.Println("ERROR:", message)
	}
}

func Fatal(message string, data ...map[string]interface{}) {
	var d map[string]interface{}
	if len(data) > 0 {
		d = data[0]
	}
	if defaultLogger != nil {
		defaultLogger.log(FATAL, message, d)
	} else {
		log.Fatal("FATAL:", message)
	}
}
