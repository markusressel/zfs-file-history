package logging

import (
	"log"
	"os"

	"github.com/pterm/pterm"
)

const (
	LoggingRootPath = "/tmp/zfs-file-history"
	LoggingFileName = "zfs-file-history.log"
	LogFilePath     = LoggingRootPath + "/" + LoggingFileName
)

// logRootPath and logFilePath are where the log is written, replaceable in tests.
var (
	logRootPath = LoggingRootPath
	logFilePath = LogFilePath
)

// debugEnabled is whether Debug writes to the log (--verbose). Only set at the start, before anything logs, so it is
// read without a lock.
var debugEnabled = false

// SetDebugEnabled sets whether Debug messages are written to the log. Must be called before anything logs.
func SetDebugEnabled(enabled bool) {
	debugEnabled = enabled
	pterm.PrintDebugMessages = enabled
}

func Printf(format string, a ...interface{}) {
	writeToLogFile(format, a...)
	// pterm.Printf(format, a...)
}

func Printfln(format string, a ...interface{}) {
	writeToLogFile(format, a...)
	// pterm.Printfln(format, a...)
}

// Debug writes to the log only with --verbose (SetDebugEnabled).
func Debug(format string, a ...interface{}) {
	if !debugEnabled {
		return
	}
	writeToLogFile(format, a...)
	// pterm.Debug.Printfln(format, a...)
}

func Success(format string, a ...interface{}) {
	writeToLogFile(format, a...)
	// pterm.Success.Printfln(format, a...)
}

func Info(format string, a ...interface{}) {
	writeToLogFile(format, a...)
	// pterm.Info.Printfln(format, a...)
}

func Warning(format string, a ...interface{}) {
	writeToLogFile(format, a...)
	// pterm.Warning.Printfln(format, a...)
}

func Error(format string, a ...interface{}) {
	writeToLogFile(format, a...)
	// pterm.Error.Printfln(format, a...)
}

func FatalWithoutStacktrace(format string, a ...interface{}) {
	writeToLogFile(format, a...)
	pterm.Fatal.WithFatal(false).Printfln(format, a...)
	os.Exit(1)
}

func Fatal(format string, a ...interface{}) {
	writeToLogFile(format, a...)
	pterm.Fatal.Printfln(format, a...)
}

func writeToLogFile(format string, a ...interface{}) {
	if len(format) <= 0 {
		return
	}
	file := openLogFile()
	defer func(file *os.File) {
		_ = file.Close()
	}(file)
	log.SetOutput(file)
	log.Printf(format, a...)
}

func openLogFile() *os.File {
	err := os.MkdirAll(logRootPath, 0777)
	if err != nil {
		log.Println(err)
	}
	err = os.Chmod(logRootPath, 0777)
	if err != nil {
		log.Println(err)
	}
	file, err := os.OpenFile(logFilePath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Println(err)
	}
	err = os.Chmod(logFilePath, 0666)
	if err != nil {
		log.Println(err)
	}
	return file
}
