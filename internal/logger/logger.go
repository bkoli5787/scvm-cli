package logger

import (
	"fmt"
	"log"
	"os"
)

var isVerbose bool
var debugLogger *log.Logger

// Init menginisialisasi logger dengan flag verbose
func Init(verbose bool) {
	isVerbose = verbose
	// Prefix [DEBUG] warna Magenta biar beda sama output biasa
	debugLogger = log.New(os.Stdout, "\033[35m[DEBUG]\033[0m ", log.Ltime)
}

// Debug mencetak pesan hanya jika mode verbose aktif
func Debug(format string, v ...interface{}) {
	if isVerbose {
		debugLogger.Printf(format, v...)
	}
}

// Error mencetak error (selalu muncul)
func Error(format string, v ...interface{}) {
	fmt.Printf("\033[31m[ERROR] "+format+"\033[0m\n", v...)
}