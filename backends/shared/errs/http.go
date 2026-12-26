package errs

import "fmt"

type HTTPError struct {
	Msg  string
	Code int
}

func (e *HTTPError) Error() string {
	return e.Msg
}

func (e *HTTPError) Unwrap() error {
	return fmt.Errorf("http error: %s", e.Msg)
}
