package logger

import (
	"bytes"
	"strings"
	"testing"
)

func TestLevels(t *testing.T) {
	var buf bytes.Buffer
	New(&buf, "info").Debug().Msg("hidden")
	if buf.Len() != 0 {
		t.Fatalf("debug must be hidden at info: %q", buf.String())
	}
	New(&buf, "debug").Debug().Msg("shown")
	if !strings.Contains(buf.String(), "shown") {
		t.Fatalf("debug must show at debug: %q", buf.String())
	}
}
