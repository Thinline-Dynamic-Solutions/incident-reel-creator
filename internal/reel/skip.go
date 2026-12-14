package reel

type skipError string

func (e skipError) Error() string { return string(e) }

// IsSkip reports a skip (not worth a reel) rather than a hard failure.
func IsSkip(err error) bool {
	_, ok := err.(skipError)
	return ok
}
