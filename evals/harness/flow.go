package harness

// A flow is one way the product is exercised with no agent under test: the code that turns an input into an
// answer. A case's ask step names a flow and gives it only data; every flow answers in the same shape, so
// one grader (grade.go) scores them all. The flows themselves are in harness/flows/.

// Session is what a flow sees of a session: ask one turn, get its JSON answer.
type Session interface {
	// Ask sends text as the next user turn and hands ok the JSON object the answer holds. When the answer
	// holds no JSON object, or ok returns an error, the session is told why and asked the same step again,
	// up to three turns in all; then Ask fails.
	Ask(text string, ok func(answer map[string]any) error) error
}

// SessionOptions are a session's system prompt and model.
type SessionOptions struct {
	System string
	Model  string
}

// Open starts a session as the lab user orlab; the caller closes every session it opened.
type Open func(o SessionOptions) Session

// Relation is one record of an answer: the relation the flow gave it, and why.
type Relation struct {
	Relation string  `json:"relation"`
	Why      *string `json:"why,omitempty"`
}

// Answer is what a flow returns for an input.
type Answer struct {
	// Every record the flow returned, with the relation it gave it and why.
	Records *OMap[Relation] `json:"records"`
	// The flow's verdict on the input as a whole, when it gives one.
	Outcome *string `json:"outcome,omitempty"`
	// Numbers the report averages: scope, records read in full…
	Meta *OMap[float64] `json:"meta,omitempty"`
}

// Rescore is a named rule that recounts an answer to input without a new session (a variant's rescore).
type Rescore func(a Answer, input *OMap[any]) (Answer, error)

// Flow runs one input, with a variant's options, and names its rescoring rules.
type Flow interface {
	Run(input, options *OMap[any], open Open) (Answer, error)
	Rescore(name string) (Rescore, bool)
}
