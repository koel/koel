// Package subsonic signs in the clients of the Subsonic API, and names the failures they know.
package subsonic

import "net/http"

// The codes of https://opensubsonic.netlify.app/docs/responses/error/ that Koel answers with.
const (
	codeGeneric            = 0
	codeMissingParameter   = 10
	codeInvalidCredentials = 40
	codeNotAuthorized      = 50
	codeNotFound           = 70
)

var (
	ErrMissingParameter   = &Error{codeMissingParameter, "Required parameter is missing."}
	ErrInvalidCredentials = &Error{codeInvalidCredentials, "Wrong username or password."}
	ErrNotAuthorized      = &Error{codeNotAuthorized, "User is not authorized for the given operation."}
	ErrNotFound           = NotFound("The requested data was not found.")
)

type Error struct {
	Code    int
	Message string
}

func Generic(message string) *Error {
	return &Error{codeGeneric, message}
}

func NotFound(message string) *Error {
	return &Error{codeNotFound, message}
}

func (err *Error) Error() string { return err.Message }

func (err *Error) StatusCode() int {
	switch err.Code {
	case codeInvalidCredentials:
		return http.StatusUnauthorized
	case codeNotAuthorized:
		return http.StatusForbidden
	case codeNotFound:
		return http.StatusNotFound
	default:
		return http.StatusBadRequest
	}
}
