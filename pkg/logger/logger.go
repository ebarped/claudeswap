// Package logger builds the zerolog logger used by the commands.
package logger

import (
	"io"

	"github.com/rs/zerolog"
)

// New returns a logger writing to w at level ("debug" or "info").
func New(w io.Writer, level string) *zerolog.Logger {
	lev := zerolog.InfoLevel
	if level == "debug" {
		lev = zerolog.DebugLevel
	}
	l := zerolog.New(zerolog.ConsoleWriter{Out: w, NoColor: true, PartsExclude: []string{zerolog.TimestampFieldName}}).Level(lev)
	return &l
}
