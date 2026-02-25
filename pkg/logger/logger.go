package logger

import (
	"log"
	"os"
)

type Logger struct {
	*log.Logger
}

func New(prefix string) *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, prefix, log.LstdFlags|log.Lmicroseconds),
	}
}
