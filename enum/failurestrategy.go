package enum

type FailureStrategy int

const (
	FastFail FailureStrategy = iota
	Ignore
	Fallback
	Abort
)
