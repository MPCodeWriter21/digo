package cli

import "fmt"

// Process exit codes shared by every command.
const (
	ExitOK          = 0
	ExitRuntime     = 1
	ExitUsage       = 2
	ExitPartial     = 3
	ExitInterrupted = 130
)

// ExitError carries an explicit process exit code.
type ExitError struct {
	Code int
	Err  error
	// Reported marks an error the command already printed. The reporter then
	// returns Code without writing a second message or JSON envelope.
	Reported bool
}

// Error implements error.
func (e *ExitError) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

// Unwrap exposes the cause.
func (e *ExitError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func usagef(format string, args ...any) error {
	return &ExitError{Code: ExitUsage, Err: fmt.Errorf(format, args...)}
}

func runtimef(format string, args ...any) error {
	return &ExitError{Code: ExitRuntime, Err: fmt.Errorf(format, args...)}
}
