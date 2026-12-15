package cli

import (
	"context"

	"github.com/franwerner/open-record/internal/infra/chat"
)

// chatFilter is governance.Filter over the chat client.
type chatFilter struct {
	client chat.Client
}

func (f chatFilter) Complete(system, user string) (string, error) {
	return f.client.Complete(context.Background(), system, user)
}

func (f chatFilter) Model() string { return f.client.Model() }
