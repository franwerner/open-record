package setup

import (
	"testing"

	"github.com/franwerner/open-record/internal/projectenv"
)

func TestJevStatusReportsSourcesWithoutTheKey(t *testing.T) {
	jev := &fakeJev{state: JevState{APIKey: true, Reachable: true, Model: "m"}}
	vars := projectenv.Merge([]string{"OPENROUTER_API_KEY=secret"}, map[string]string{"OPENRECORD_JEV_ENDPOINT": "https://local"})
	report, err := JevStatus(Deps{Jev: jev}, vars)
	if err != nil {
		t.Fatal(err)
	}
	if jev.probeKey != "secret" {
		t.Errorf("probed with key %q, want the merged key", jev.probeKey)
	}
	if report.Endpoint != "https://local" || !report.Ready() {
		t.Errorf("report = %+v, want ready against https://local", report)
	}
	if report.Sources != (JevSources{Key: "env", Endpoint: "dotenv"}) {
		t.Errorf("sources = %+v", report.Sources)
	}
}

// Not ready is still a report: no key, or an endpoint that did not answer.
func TestJevStatusIsNotReadyWithoutAKeyOrAnAnswer(t *testing.T) {
	jev := &fakeJev{}
	report, err := JevStatus(Deps{Jev: jev}, projectenv.Merge(nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	if jev.probeKey != "" || report.Ready() {
		t.Errorf("key %q, ready %v; want no key and not ready", jev.probeKey, report.Ready())
	}
	if report.Sources != (JevSources{Key: "unset", Endpoint: "unset"}) {
		t.Errorf("sources = %+v", report.Sources)
	}

	unreachable := &fakeJev{state: JevState{APIKey: true, Trouble: "timeout"}}
	report, _ = JevStatus(Deps{Jev: unreachable}, projectenv.Merge([]string{"OPENROUTER_API_KEY=k"}, nil))
	if report.Ready() {
		t.Error("an endpoint that did not answer reported ready")
	}
}

func TestJevStatusRefusesAnInvalidEndpointBeforeProbing(t *testing.T) {
	jev := &fakeJev{}
	_, err := JevStatus(Deps{Jev: jev}, projectenv.Merge([]string{"OPENRECORD_JEV_ENDPOINT=bad"}, nil))
	wantUsage(t, err, "endpoint bad is not a URL")
	if jev.probed {
		t.Error("probed an endpoint that did not validate")
	}
}
