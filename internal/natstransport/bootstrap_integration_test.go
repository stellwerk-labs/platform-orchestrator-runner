//go:build integration

package natstransport

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/stellwerk-labs/golib/hmessaging"
	"github.com/stretchr/testify/require"
)

func TestAgentJetStreamBootstrapRetainsExistingData(t *testing.T) {
	require.Equal(t, "1", os.Getenv("AGENT_DELIVERY_ISOLATED"), "requires an owned broker")
	url := os.Getenv("AGENT_DELIVERY_NATS_URL")
	require.NotEmpty(t, url)
	connection, err := nats.Connect(url, nats.Timeout(5*time.Second))
	require.NoError(t, err)
	defer connection.Close()

	js, err := jetstream.New(connection)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	require.NoError(t, BootstrapProtectedBroker(ctx, js))

	subject, err := hmessaging.RunnerCommandSubject(uuid.NewString(), uuid.NewString())
	require.NoError(t, err)
	ack, err := js.Publish(ctx, subject, []byte("retained-command"))
	require.NoError(t, err)
	bundles, err := js.ObjectStore(ctx, "PO_RUNNER_BUNDLES")
	require.NoError(t, err)
	name := uuid.NewString()
	_, err = bundles.PutBytes(ctx, name, []byte("retained-bundle"))
	require.NoError(t, err)

	check := func(commandLimit, bundleLimit int64) {
		t.Helper()
		commands, err := js.Stream(ctx, hmessaging.RunnerCommandsStreamName)
		require.NoError(t, err)
		info := commands.CachedInfo()
		require.Equal(t, jetstream.WorkQueuePolicy, info.Config.Retention)
		require.Equal(t, commandLimit, info.Config.MaxBytes)
		require.Equal(t, 30*24*time.Hour, info.Config.MaxAge)
		require.Equal(t, 10*time.Minute, info.Config.Duplicates)
		require.True(t, info.Config.AllowMsgTTL)
		message, err := commands.GetMsg(ctx, ack.Sequence)
		require.NoError(t, err)
		require.Equal(t, []byte("retained-command"), message.Data)
		store, err := js.Stream(ctx, "OBJ_PO_RUNNER_BUNDLES")
		require.NoError(t, err)
		require.Equal(t, bundleLimit, store.CachedInfo().Config.MaxBytes)
		require.Equal(t, 31*24*time.Hour, store.CachedInfo().Config.MaxAge)
		body, err := bundles.GetBytes(ctx, name)
		require.NoError(t, err)
		require.Equal(t, []byte("retained-bundle"), body)
	}

	require.NoError(t, BootstrapProtectedBroker(ctx, js))
	check(256<<20, 768<<20)

	require.NoError(t, BootstrapPlatformBroker(ctx, js, PlatformBrokerLimits{
		Replicas: 1, Events: 1 << 30, RunnerCommands: 400 << 20, RunnerEvents: 1 << 30,
		DeadLetters: 512 << 20, RunnerLogs: 2 << 30, RunnerBundles: 3 << 30,
	}))
	check(400<<20, 3<<30)
	deadLetters, err := js.Stream(ctx, hmessaging.DeadLettersStreamName)
	require.NoError(t, err)
	require.Equal(t, 90*24*time.Hour, deadLetters.CachedInfo().Config.MaxAge)
}
