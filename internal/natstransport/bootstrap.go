package natstransport

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/stellwerk-labs/golib/hnats"
)

type PlatformBrokerLimits struct {
	Replicas       int          `env:"NATS_BOOTSTRAP_REPLICAS,required"`
	Events         storageBytes `env:"NATS_BOOTSTRAP_MAX_EVENTS,required"`
	RunnerCommands storageBytes `env:"NATS_BOOTSTRAP_MAX_RUNNER_COMMANDS,required"`
	RunnerEvents   storageBytes `env:"NATS_BOOTSTRAP_MAX_RUNNER_EVENTS,required"`
	DeadLetters    storageBytes `env:"NATS_BOOTSTRAP_MAX_DEAD_LETTERS,required"`
	RunnerLogs     storageBytes `env:"NATS_BOOTSTRAP_MAX_RUNNER_LOGS,required"`
	RunnerBundles  storageBytes `env:"NATS_BOOTSTRAP_MAX_RUNNER_BUNDLES,required"`
}

type storageBytes int64

var storageSizePattern = regexp.MustCompile(`^([0-9]+)\s*(?:B|([KMGT])(?:I?B)?)?$`)

// Keep the binary units understood by the previous NATS CLI bootstrap.
func (s *storageBytes) UnmarshalText(text []byte) error {
	value := strings.ToUpper(strings.TrimSpace(string(text)))
	if value == "-1" {
		*s = -1
		return nil
	}
	match := storageSizePattern.FindStringSubmatch(value)
	if match == nil {
		return errors.New("invalid NATS storage limit")
	}
	size, err := strconv.ParseUint(match[1], 10, 63)
	shift := uint(10 * strings.Index(" KMGT", match[2]))
	if err != nil || size > math.MaxInt64>>shift {
		return errors.New("invalid NATS storage limit")
	}
	*s = storageBytes(size << shift)
	return nil
}

func BootstrapPlatformBroker(ctx context.Context, js jetstream.JetStream, limits PlatformBrokerLimits) error {
	if limits.Replicas < 1 {
		return errors.New("NATS bootstrap requires at least one replica")
	}
	events := hnats.EventsStreamConfig(limits.Replicas)
	events.MaxBytes = int64(limits.Events)
	commands := hnats.RunnerCommandsStreamConfig(limits.Replicas)
	commands.MaxBytes = int64(limits.RunnerCommands)
	runnerEvents := hnats.RunnerEventsStreamConfig(limits.Replicas)
	runnerEvents.MaxBytes = int64(limits.RunnerEvents)
	deadLetters := hnats.DeadLettersStreamConfig(limits.Replicas)
	deadLetters.MaxBytes = int64(limits.DeadLetters)
	return bootstrapBroker(ctx, js, []jetstream.StreamConfig{events, commands, runnerEvents, deadLetters},
		runnerBuckets(limits.Replicas, int64(limits.RunnerLogs), int64(limits.RunnerBundles)))
}

func BootstrapProtectedBroker(ctx context.Context, js jetstream.JetStream) error {
	commands := hnats.RunnerCommandsStreamConfig(1)
	commands.MaxBytes = 256 << 20
	events := hnats.RunnerEventsStreamConfig(1)
	events.MaxBytes = 256 << 20
	return bootstrapBroker(ctx, js, []jetstream.StreamConfig{commands, events}, runnerBuckets(1, 512<<20, 768<<20))
}

func runnerBuckets(replicas int, logsLimit, bundlesLimit int64) []jetstream.ObjectStoreConfig {
	return []jetstream.ObjectStoreConfig{
		{Bucket: "PO_RUNNER_LOGS", Storage: jetstream.FileStorage, Replicas: replicas, TTL: 30 * 24 * time.Hour, MaxBytes: logsLimit},
		{Bucket: "PO_RUNNER_BUNDLES", Storage: jetstream.FileStorage, Replicas: replicas, TTL: 31 * 24 * time.Hour, MaxBytes: bundlesLimit},
	}
}

// Keep settings outside the bootstrap contract and retained data when updating.
func bootstrapBroker(ctx context.Context, js jetstream.JetStream, streams []jetstream.StreamConfig, buckets []jetstream.ObjectStoreConfig) error {
	for _, desired := range streams {
		stream, err := js.Stream(ctx, desired.Name)
		switch {
		case errors.Is(err, jetstream.ErrStreamNotFound):
			_, err = js.CreateStream(ctx, desired)
		case err == nil:
			current := stream.CachedInfo().Config
			current.Subjects = desired.Subjects
			current.MaxAge = desired.MaxAge
			current.MaxBytes = desired.MaxBytes
			current.Duplicates = desired.Duplicates
			current.AllowMsgTTL = desired.AllowMsgTTL
			_, err = js.UpdateStream(ctx, current)
		}
		if err != nil {
			return fmt.Errorf("reconcile protected stream %s: %w", desired.Name, err)
		}
	}

	for _, desired := range buckets {
		stream, err := js.Stream(ctx, "OBJ_"+desired.Bucket)
		switch {
		case errors.Is(err, jetstream.ErrStreamNotFound):
			_, err = js.CreateObjectStore(ctx, desired)
		case err == nil:
			current := stream.CachedInfo().Config
			current.MaxAge = desired.TTL
			current.MaxBytes = desired.MaxBytes
			current.Replicas = desired.Replicas
			_, err = js.UpdateStream(ctx, current)
		}
		if err != nil {
			return fmt.Errorf("reconcile protected object bucket %s: %w", desired.Bucket, err)
		}
	}
	return nil
}
