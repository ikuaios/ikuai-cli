package cliapp

// AuthError indicates missing or invalid authentication.
type AuthError struct {
	Message string
}

func (e *AuthError) Error() string { return e.Message }

// ValidationError indicates invalid user input (bad JSON, invalid flag values).
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }
