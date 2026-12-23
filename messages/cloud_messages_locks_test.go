package messages

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/nayarsystems/idefix-go/normalize"
	"github.com/stretchr/testify/require"
)

// throughJSON sends a message the way the transport does with the JSON encoding.
func throughJSON(t *testing.T, input any) map[string]any {
	t.Helper()
	data, err := ToMsi(input)
	require.NoError(t, err)
	require.NoError(t, normalize.EncodeTypes(data, &normalize.EncodeTypesOpts{BytesToB64: true}))
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	res := map[string]any{}
	require.NoError(t, json.Unmarshal(raw, &res))
	return res
}

func TestLockResponses(t *testing.T) {
	lock := &Lock{
		Domain:    "a.b",
		Name:      "gsr2:device:1",
		Owner:     "tech@example.com",
		Grant:     "g1",
		Meta:      map[string]any{"purpose": "commissioning"},
		Since:     time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC),
		ExpiresAt: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC),
	}

	wire := throughJSON(t, lock)
	require.Equal(t, "2026-12-18T10:00:00Z", wire["expiresAt"])
	got := &Lock{}
	require.NoError(t, ParseMsg(wire, got))
	require.Equal(t, lock, got)

	wire = throughJSON(t, &LockGetResponseMsg{Lock: lock})
	require.Equal(t, "2026-12-18T09:00:00Z", wire["lock"].(map[string]any)["since"])
	getRes := &LockGetResponseMsg{}
	require.NoError(t, ParseMsg(wire, getRes))
	require.Equal(t, lock, getRes.Lock)

	require.Empty(t, throughJSON(t, &LockGetResponseMsg{}))

	wire = throughJSON(t, &DomainGetLocksResponseMsg{Locks: []*Lock{lock}})
	listRes := &DomainGetLocksResponseMsg{}
	require.NoError(t, ParseMsg(wire, listRes))
	require.Equal(t, []*Lock{lock}, listRes.Locks)
}

func TestLockAcquireTTL(t *testing.T) {
	msg := &LockAcquireMsg{Domain: "a", Name: "n", TTL: time.Hour}
	wire := throughJSON(t, msg)
	require.NoError(t, normalize.DecodeTypes(wire))
	got := &LockAcquireMsg{}
	require.NoError(t, ParseMsg(wire, got))
	require.Equal(t, msg, got)

	// The way idefix-js sends it.
	got = &LockAcquireMsg{}
	require.NoError(t, ParseMsg(map[string]any{"ttl": "60m"}, got))
	require.Equal(t, time.Hour, got.TTL)
}
