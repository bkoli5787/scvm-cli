package logger

import (
	"fmt"
	"log"
	"os"
)

var isVerbose bool
var debugLogger *log.Logger

// Initialize logger for verbose mode
func Init(verbose bool) {
	isVerbose = verbose
	debugLogger = log.New(os.Stdout, "\033[35m[DEBUG]\033[0m ", log.Ltime)
}

// Debug monitoring debug messages (only in verbose mode)
func Debug(format string, v ...interface{}) {
	if isVerbose {
		debugLogger.Printf(format, v...)
	}
}

// Error printing error messages
func Error(format string, v ...interface{}) {
	fmt.Printf("\033[31m[ERROR] "+format+"\033[0m\n", v...)
}