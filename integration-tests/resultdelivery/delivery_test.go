//go:build integration

package resultdelivery

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/stellwerk-labs/golib/hmessaging"
	"github.com/stellwerk-labs/golib/hnats"
	"github.com/stellwerk-labs/platform-orchestrator-runner/internal/gateway"
	"github.com/stretchr/testify/require"
)

func TestResultDeliveryAfterApply(t *testing.T) {
	binary := os.Getenv("RUNNER_DELIVERY_TEST_BINARY")
	require.NotEmpty(t, binary)
	address, err := url.Parse(os.Getenv("NATS_TEST_URL"))
	require.NoError(t, err)
	require.Contains(t, []string{"127.0.0.1", "localhost"}, address.Hostname(), "this test only accepts a local broker")
	connection, err := nats.Connect(address.String())
	require.NoError(t, err)
	t.Cleanup(connection.Close)
	js, err := connection.JetStream()
	require.NoError(t, err)
	modern, err := hnats.NewJetStream(connection)
	require.NoError(t, err)
	require.NoError(t, hnats.EnsureStandardStreams(t.Context(), modern, 1))
	for _, bucket := range []string{"PO_RUNNER_BUNDLES", "PO_RUNNER_LOGS"} {
		_, err := js.ObjectStore(bucket)
		if errors.Is(err, nats.ErrBucketNotFound) || errors.Is(err, nats.ErrStreamNotFound) {
			_, err = js.CreateObjectStore(&nats.ObjectStoreConfig{Bucket: bucket, Storage: nats.FileStorage, MaxBytes: 64 << 20})
		}
		require.NoError(t, err)
	}
	backend, err := gateway.NewNATSBackend(connection)
	require.NoError(t, err)
	key, _, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	der, err := x509.MarshalPKIXPublicKey(key)
	require.NoError(t, err)
	publicKey := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	bundles, err := js.ObjectStore("PO_RUNNER_BUNDLES")
	require.NoError(t, err)
	for _, scenario := range []string{"healthy", "drop_before_accept", "drop_after_accept"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
			defer cancel()
			deployment := uuid.NewString()
			org := "delivery-" + strings.ReplaceAll(deployment, "-", "")
			const runnerID = "local-runner"
			const salt = "isolated-result-delivery-token-salt"
			server, err := gateway.NewServer(gateway.ServerConfig{
				Backend: backend, RunnerTokenSalt: salt, ReceiptKey: bytes.Repeat([]byte{7}, 32),
				PublicKeys: gateway.StaticPublicKeyResolver{OrganizationID: org, RunnerID: runnerID, PublicKey: publicKey},
			})
			require.NoError(t, err)
			target := httptest.NewServer(server.Handler())
			t.Cleanup(target.Close)
			proxy, posts := resultProxy(t, target.URL, scenario)
			_, err = bundles.PutBytes(org+"/"+deployment, deploymentBundle(t))
			require.NoError(t, err)
			directory, err := os.MkdirTemp("/tmp", "result-delivery-")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, os.RemoveAll(directory)) })
			folder := filepath.Join(directory, "iac")
			digest := sha256.Sum256([]byte(salt + org + deployment))
			command := exec.CommandContext(ctx, binary, "standard")
			command.Env = []string{
				"PATH=" + os.Getenv("PATH"), "TMPDIR=" + os.TempDir(),
				"ORG_ID=" + org, "RUNNER_ID=" + runnerID, "DEPLOYMENT_ID=" + deployment,
				"MODE=deploy", "IAC_BACKEND=opentofu", "IAC_CODE_DIR=" + folder,
				"TOKEN=" + base64.RawURLEncoding.EncodeToString(digest[:]),
				"RUNNER_GATEWAY_URL=" + proxy.URL, "TF_IN_AUTOMATION=1",
			}
			output, runErr := command.CombinedOutput()
			state, err := os.ReadFile(filepath.Join(folder, "terraform.tfstate"))
			require.NoError(t, err, "%s", output)
			var actual struct {
				Resources []struct {
					Type      string
					Instances []struct{ Attributes map[string]interface{} }
				}
			}
			require.NoError(t, json.Unmarshal(state, &actual))
			require.Len(t, actual.Resources, 1, "%s", output)
			require.Equal(t, "terraform_data", actual.Resources[0].Type)
			require.NotEmpty(t, actual.Resources[0].Instances[0].Attributes["id"])
			require.Contains(t, string(output), "Apply complete")
			subject, err := hmessaging.RunnerEventSubject(org, runnerID, "deployment-result")
			require.NoError(t, err)
			result, resultErr := js.GetLastMsg(hmessaging.RunnerEventsStreamName, subject)
			t.Logf("real_apply_completed=true result_posts=%d durable_result=%t runner_error=%v", posts.Load(), resultErr == nil, runErr)
			if evidence := os.Getenv("RESULT_DELIVERY_EVIDENCE_DIR"); evidence != "" {
				require.NoError(t, os.MkdirAll(evidence, 0o700))
				name := scenario
				require.NoError(t, os.WriteFile(filepath.Join(evidence, name+".log"), output, 0o600))
				require.NoError(t, os.WriteFile(filepath.Join(evidence, name+".tfstate"), state, 0o600))
			}
			require.NoError(t, runErr, "%s", output)
			require.NoError(t, resultErr, "completed IaC must have a durable deployment result")
			wantPosts := int32(2)
			if scenario == "healthy" {
				wantPosts = 1
			}
			require.Equal(t, wantPosts, posts.Load(), "the selected transport failure must actually occur")
			var envelope hmessaging.EventEnvelope
			require.NoError(t, json.Unmarshal(result.Data, &envelope))
			var body map[string]interface{}
			require.NoError(t, json.Unmarshal(envelope.Payload, &body))
			require.Equal(t, "success", body["status"])
			info, err := js.StreamInfo(hmessaging.RunnerEventsStreamName, &nats.StreamInfoRequest{SubjectsFilter: subject})
			require.NoError(t, err)
			require.Equal(t, uint64(1), info.State.Subjects[subject], "lost acknowledgements must not duplicate persisted results")
		})
	}
}

func resultProxy(t *testing.T, target, scenario string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	upstream, err := url.Parse(target)
	require.NoError(t, err)
	forward := httputil.NewSingleHostReverseProxy(upstream)
	posts := new(atomic.Int32)
	var lostAck atomic.Bool
	acceptedResponseLost := errors.New("injected accepted-response loss")
	forward.ModifyResponse = func(response *http.Response) error {
		if scenario == "drop_after_accept" && response.StatusCode == http.StatusAccepted &&
			strings.HasSuffix(response.Request.URL.Path, "/results") && lostAck.CompareAndSwap(false, true) {
			return acceptedResponseLost
		}
		return nil
	}
	forward.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		if !errors.Is(err, acceptedResponseLost) {
			t.Error(err)
		}
		cutConnection(t, w)
	}
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/results") {
			if posts.Add(1) == 1 && scenario == "drop_before_accept" {
				cutConnection(t, w)
				return
			}
		}
		forward.ServeHTTP(w, r)
	}))
	t.Cleanup(proxy.Close)
	if scenario == "drop_after_accept" {
		t.Cleanup(func() { require.True(t, lostAck.Load(), "the accepted gateway response must actually be cut") })
	}
	return proxy, posts
}

func cutConnection(t *testing.T, w http.ResponseWriter) {
	t.Helper()
	socket, _, err := w.(http.Hijacker).Hijack()
	if err != nil {
		t.Error(err)
		return
	}
	_ = socket.Close()
}

func deploymentBundle(t *testing.T) []byte {
	t.Helper()
	content, err := os.ReadFile("testdata/main.tf")
	require.NoError(t, err)
	var buffer bytes.Buffer
	compressed := gzip.NewWriter(&buffer)
	archive := tar.NewWriter(compressed)
	require.NoError(t, archive.WriteHeader(&tar.Header{Name: "main.tf", Mode: 0o600, Size: int64(len(content))}))
	_, err = archive.Write(content)
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	require.NoError(t, compressed.Close())
	return buffer.Bytes()
}
