package governance

// Git runs one git command in dir and returns its standard output. This
// feature never calls it itself: impact and the file-governance lookup hand it to internal/check, which
// lists the files git tracks to find @record annotations
// (annotation.Git). cli wires in internal/infra/git.
type Git interface {
	Output(dir string, args ...string) ([]byte, error)
}

// Reviewer opens the session `impact --for-review` has its records reviewed
// in, and names the model it runs. What to ask it and how to read its answers
// are this feature's rules (reviewer.go); cli wires in
// internal/infra/claudesession.
type Reviewer interface {
	Open(system string) (ReviewSession, error)
	Model() string
}

// ReviewSession is one open session: each Ask is its next turn, answered with
// text. Close ends it.
type ReviewSession interface {
	Ask(prompt string) (string, error)
	Close()
}
