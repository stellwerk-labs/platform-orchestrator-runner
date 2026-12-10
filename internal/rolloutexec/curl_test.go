package rolloutexec

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCurlStopsAtRedirectAndTimeout(t *testing.T) {
	var followed atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/unexpected", http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("/unexpected", func(http.ResponseWriter, *http.Request) { followed.Add(1) })
	mux.HandleFunc("/slow", func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	server := httptest.NewServer(mux)
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	require.Equal(t, "curl_http_error", ExecuteCurl(ctx, Request{}, CurlParameters{URL: server.URL + "/redirect", Method: http.MethodGet}, nil))
	require.Zero(t, followed.Load())
	deadline, cancelDeadline := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancelDeadline()
	require.Equal(t, "curl_timed_out", ExecuteCurl(deadline, Request{}, CurlParameters{URL: server.URL + "/slow", Method: http.MethodGet}, nil))
}

func TestCurlContextSelectionEncodesPointersAndPreservesNumbers(t *testing.T) {
	input := Request{Manifest: json.RawMessage(`{"a/b":{"a~b":[9007199254740993]}}`)}
	parameters := CurlParameters{URL: "https://example.test?existing=one", Method: http.MethodGet, Query: map[string]string{"value": "/manifest/a~1b/a~0b/0"}}
	request, err := parameters.buildRequest(t.Context(), input, nil)
	require.NoError(t, err)
	require.Equal(t, "one", request.URL.Query().Get("existing"))
	require.Equal(t, "9007199254740993", request.URL.Query().Get("value"))
	parameters.Query["value"] = "/outputs/private"
	_, err = parameters.buildRequest(t.Context(), input, nil)
	require.ErrorIs(t, err, errInvalidCurlParameters)
}
