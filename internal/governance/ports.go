package governance

// Git runs one git command in dir and returns its standard output. The
// store's checks use it to list the files git tracks when they look for
// @record annotations; cli wires in internal/infra/git.
type Git interface {
	Output(dir string, args ...string) ([]byte, error)
}
