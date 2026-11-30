package records

// Git runs one git command in dir and returns its standard output. This
// feature never calls it itself: validate hand it to internal/check, which
// lists the files git tracks to find @record annotations
// (annotation.Git). cli wires in internal/infra/git.
type Git interface {
	Output(dir string, args ...string) ([]byte, error)
}
