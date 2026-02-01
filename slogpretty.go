package slogpretty

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	slogmulti "github.com/samber/slog-multi"
	"github.com/suhaskarnik/slogpretty/pretty"
)

var Log *slog.Logger

func Init(prefix string, logPath string, stdIolevel slog.Leveler, fileLevel slog.Leveler) (*slog.Logger, func(), error) {
	timeStr := time.Now().Format("20060102150405")

	logFile := filepath.Join(logPath, fmt.Sprintf("%s-%s.log", prefix, timeStr))

	fileHandler, closer, err := newFileHandler(logFile, &slog.HandlerOptions{
		Level: fileLevel,
	})
	if err != nil {
		return nil, nil, err
	}

	stdoutOpts := &slog.HandlerOptions{
		Level: stdIolevel,
	}
	stdoutHandler := pretty.NewHandler(stdoutOpts)

	Log = slog.New(
		slogmulti.Fanout(
			fileHandler,
			stdoutHandler,
		),
	)

	cleanup := func() {
		_ = closer()
	}

	return Log, cleanup, nil
}

func Step(stepName string) *slog.Logger {
	return Log.With("step", stepName)
}
