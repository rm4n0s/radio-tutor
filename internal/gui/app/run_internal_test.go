package app

import (
	"io"
	"log/slog"
	"testing"
)

// TestWindowOptsLeaveTheErrorReporterToGlutter pins how the app treats the
// errors that Glutter reports, among them the GoErrUndelivered report of work
// that failed after its screen was gone: the window gets no ErrorReporter of its
// own, so Glutter's default logs every reported error, as the whole *errors.Error
// (tag, route, metadata with originalTag and originalRoute), through the app's
// log. The app never exits or shows a crash dialog for a reported error. A
// reporter of the app's own must tell GoErrUndelivered from a crash by its tag.
func TestWindowOptsLeaveTheErrorReporterToGlutter(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	tests := []struct {
		name string
		env  *Env
		want *slog.Logger
	}{
		{"with the app's log", &Env{Log: log}, log},
		{"without an environment", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := windowOpts(Title, AlreadyRunningSize, AlreadyRunningSize, tt.env)
			if opts.ErrorReporter != nil {
				t.Error("the window has an ErrorReporter of its own; it must tell GoErrUndelivered from a crash by its tag")
			}
			if opts.Logger != tt.want {
				t.Errorf("Logger = %p, want %p", opts.Logger, tt.want)
			}
		})
	}
}
