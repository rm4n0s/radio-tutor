package testutil

import (
	"context"
	"log/slog"
	"sync"

	"github.com/rm4n0s/radio-tutor/internal/gui/app"
)

// ErrorLog is an slog.Handler that keeps the error attributes of the records an
// app logs, so that a test can assert the route of an error that a screen logs
// (GoErr hands the error of its work to the UI thread, and the screen logs it
// there). Attach it in Options.Before, before the window opens: the screens read
// Env.Log when they log, from any goroutine.
type ErrorLog struct {
	mu   sync.Mutex
	errs []error
}

// Attach makes env log into l (and nowhere else).
func (l *ErrorLog) Attach(env *app.Env) { env.Log = slog.New(l) }

// Errors returns the errors logged so far, oldest first.
func (l *ErrorLog) Errors() []error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]error(nil), l.errs...)
}

// Enabled reports that every level is kept.
func (l *ErrorLog) Enabled(context.Context, slog.Level) bool { return true }

// WithAttrs returns l: the attributes of a derived logger are not kept.
func (l *ErrorLog) WithAttrs([]slog.Attr) slog.Handler { return l }

// WithGroup returns l: groups are not kept.
func (l *ErrorLog) WithGroup(string) slog.Handler { return l }

// Handle keeps the attributes of the record that are errors.
func (l *ErrorLog) Handle(_ context.Context, r slog.Record) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	r.Attrs(func(a slog.Attr) bool {
		if err, ok := a.Value.Any().(error); ok {
			l.errs = append(l.errs, err)
		}
		return true
	})
	return nil
}
