package governance

// Git runs one git command in dir and returns its standard output. This
// feature never calls it itself: impact and the file-governance lookup hand it to internal/check, which
// lists the files git tracks to find @record annotations
// (annotation.Git). cli wires in internal/infra/git.
type Git interface {
	Output(dir string, args ...string) ([]byte, error)
}

// Filter is the filter model (`impact --for-review`): it is sent one system
// and one user message and returns its answer as text, and names the model it
// asks. What to ask it and how to read its answer are this feature's rules
// (filter.go); cli wires in internal/infra/chat.
type Filter interface {
	Complete(system, user string) (string, error)
	Model() string
}
