package slogpretty

import (
	"log/slog"
	"os"
	"path/filepath"
)

func newFileHandler(logFileName string, opts *slog.HandlerOptions) (*slog.TextHandler, func() error, error) {
	logDir := filepath.Dir(logFileName)

	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, nil, err
	}

	file, err := os.OpenFile(logFileName, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, nil, err
	}

	fileHandler := slog.NewTextHandler(file, opts)

	return fileHandler, file.Close, nil
}
