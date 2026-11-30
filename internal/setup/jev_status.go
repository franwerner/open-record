package setup

import (
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/projectenv"
)

// JevSources is where the key and the endpoint override came from — never
// the key itself, which JevStatus never puts anywhere in the report.
type JevSources struct {
	Key      string `json:"key"`
	Endpoint string `json:"endpoint"`
}

// JevReport is what probing Jev found plus the sources (JS-1). The embed
// keeps every probe field at the same place in the JSON object.
type JevReport struct {
	JevState
	Sources JevSources `json:"sources"`
}

// Ready is whether a search could use Jev: a key is present and the
// endpoint answered. A report that is not ready still goes on stdout; the
// command exits non-zero on top of it, so a script notices without parsing
// prose.
func (r JevReport) Ready() bool {
	return r.APIKey && r.Reachable
}

// JevStatus reports whether a search could reach Jev: the key is present
// (without ever revealing it), and the endpoint answered a minimal request.
// Without a key it never contacts the endpoint — there is no request a
// missing key could plausibly send. vars is the invocation's merged
// environment; an endpoint override it carries that is not valid is a usage
// error.
func JevStatus(d Deps, vars projectenv.Vars) (JevReport, error) {
	endpoint, err := d.Jev.Endpoint(vars.Getenv)
	if err != nil {
		return JevReport{}, finding.Errorf(finding.CodeUsage, "%v", err)
	}
	state := d.Jev.Probe(vars.Getenv("OPENROUTER_API_KEY"), endpoint)
	return JevReport{
		JevState: state,
		Sources: JevSources{
			Key:      string(vars.Source("OPENROUTER_API_KEY")),
			Endpoint: string(vars.Source("OPENRECORD_JEV_ENDPOINT")),
		},
	}, nil
}
