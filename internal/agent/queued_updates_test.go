package agent

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	openuem_nats "github.com/open-uem/nats"
	"github.com/stretchr/testify/assert"
)

// fakeJetStreamMsg is a queued message the agent consumer could receive
type fakeJetStreamMsg struct {
	subject   string
	data      []byte
	acked     bool
	nakDelay  time.Duration
	haveNak   bool
	haveNaked bool
}

func (m *fakeJetStreamMsg) Metadata() (*jetstream.MsgMetadata, error) { return nil, nil }
func (m *fakeJetStreamMsg) Data() []byte                              { return m.data }
func (m *fakeJetStreamMsg) Headers() nats.Header                      { return nil }
func (m *fakeJetStreamMsg) Subject() string                           { return m.subject }
func (m *fakeJetStreamMsg) Reply() string                             { return "" }
func (m *fakeJetStreamMsg) Ack() error                                { m.acked = true; return nil }
func (m *fakeJetStreamMsg) DoubleAck(context.Context) error           { m.acked = true; return nil }
func (m *fakeJetStreamMsg) Nak() error                                { m.haveNak = true; return nil }
func (m *fakeJetStreamMsg) NakWithDelay(delay time.Duration) error {
	m.haveNak = true
	m.nakDelay = delay
	return nil
}
func (m *fakeJetStreamMsg) InProgress() error             { return nil }
func (m *fakeJetStreamMsg) Term() error                   { return nil }
func (m *fakeJetStreamMsg) TermWithReason(_ string) error { return nil }

func queuedUpdateRequest(t *testing.T, request openuem_nats.UpdatePackagesRequest) []byte {
	data, err := json.Marshal(request)
	assert.NoError(t, err)
	return data
}

// TestQueuedUpdatePackagesRefusals checks that a queued update run is not
// started when it can't be, without asking the agent for its updates
func TestQueuedUpdatePackagesRefusals(t *testing.T) {
	newAgent := func() *Agent {
		return &Agent{updates: loadUpdateRunTracker(filepath.Join(t.TempDir(), updateRunFilename))}
	}

	// A malformed request is acknowledged, so it isn't redelivered forever
	a := newAgent()
	msg := &fakeJetStreamMsg{subject: "agent.update.packages.some-agent", data: []byte("not json")}
	a.QueuedUpdatePackagesHandler(msg)
	assert.True(t, msg.acked, "a malformed request is acknowledged")
	assert.Nil(t, a.updates.lastRun(), "no run was started")

	// A request that is too old is acknowledged, e.g. for a computer that was
	// switched off for months
	a = newAgent()
	msg = &fakeJetStreamMsg{
		subject: "agent.update.packages.some-agent",
		data: queuedUpdateRequest(t, openuem_nats.UpdatePackagesRequest{
			AgentId:     "some-agent",
			RequestedAt: time.Now().Add(-queuedUpdateRequestMaxAge - time.Hour),
		}),
	}
	a.QueuedUpdatePackagesHandler(msg)
	assert.True(t, msg.acked, "an old request is acknowledged")
	assert.Nil(t, a.updates.lastRun(), "no run was started")

	// A request that selects packages only the agent ignores is acknowledged
	// without a run: every selected package is ignored
	a = newAgent()
	msg = &fakeJetStreamMsg{
		subject: "agent.update.packages.some-agent",
		data: queuedUpdateRequest(t, openuem_nats.UpdatePackagesRequest{
			AgentId: "some-agent",
			Packages: []openuem_nats.AvailableUpdate{
				{PackageId: "Git.Git", PackageName: "Git"},
			},
			IgnoredPackageIDs: []string{"Git.Git"},
		}),
	}
	a.QueuedUpdatePackagesHandler(msg)
	assert.True(t, msg.acked, "a request of ignored packages only is acknowledged")
	assert.Nil(t, a.updates.lastRun(), "no run was started")

	// A request that arrives while a run is in progress is negatively
	// acknowledged, so it's delivered again later
	a = newAgent()
	assert.True(t, a.updates.start(1))
	msg = &fakeJetStreamMsg{
		subject: "agent.update.packages.some-agent",
		data: queuedUpdateRequest(t, openuem_nats.UpdatePackagesRequest{
			AgentId:     "some-agent",
			RequestedAt: time.Now(),
		}),
	}
	a.QueuedUpdatePackagesHandler(msg)
	assert.False(t, msg.acked, "a request during a run is not acknowledged")
	assert.True(t, msg.haveNak, "a request during a run is negatively acknowledged")
	assert.Equal(t, queuedUpdateRequestRetryDelay, msg.nakDelay)
	assert.True(t, a.updates.lastRun().Running(), "the in progress run is untouched")
}
