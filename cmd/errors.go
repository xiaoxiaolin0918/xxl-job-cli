package cmd

// PrintedError means the ok-envelope was already written (failures go to stderr).
type PrintedError struct {
	Msg  string
	Code int
}

func (e *PrintedError) Error() string {
	if e == nil || e.Msg == "" {
		return "command failed"
	}
	return e.Msg
}

func (e *PrintedError) ExitCode() int {
	if e == nil || e.Code == 0 {
		return 1
	}
	return e.Code
}
