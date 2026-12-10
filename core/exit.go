package core

import "fmt"

// ExitError carries a process exit code for CLI entries.
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("exit code %d", e.Code)
}

func (e *ExitError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// ExitCode returns the process exit code.
func (e *ExitError) ExitCode() int {
	if e == nil {
		return 0
	}
	return e.Code
}
