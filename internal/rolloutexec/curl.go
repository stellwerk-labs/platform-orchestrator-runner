package rolloutexec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	steps "github.com/stellwerk-labs/platform-orchestrator-runner/internal/pipelinesteps"
)

const (
	CurlCapability = "pipeline.curl.v1"
	CurlPreDeploy  = "curl-pre-deploy-v1"
	CurlPostDeploy = "curl-post-deploy-v1"
)

type CurlParameters struct {
	URL          string            `json:"url"`
	Method       string            `json:"method"`
	Timeout      int               `json:"timeout_seconds"`
	AbortOnError bool              `json:"abort_on_error"`
	SendContext  bool              `json:"send_context"`
	Query        map[string]string `json:"query"`
}

var errInvalidCurlParameters = errors.New("invalid curl parameters")

func ParseCurlParameters(raw json.RawMessage) (CurlParameters, error) {
	var parameters CurlParameters
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if len(raw) > 16<<10 || decoder.Decode(&parameters) != nil || decoder.Decode(new(any)) != io.EOF {
		return parameters, errInvalidCurlParameters
	}
	endpoint, err := url.Parse(parameters.URL)
	if err != nil || len(parameters.URL) > 4096 || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Fragment != "" || endpoint.Scheme != "http" && endpoint.Scheme != "https" {
		return parameters, errInvalidCurlParameters
	}
	if parameters.Timeout < 1 || parameters.Timeout > 14400 || len(parameters.Query) > 32 {
		return parameters, errInvalidCurlParameters
	}
	if parameters.Method == "" {
		parameters.Method = http.MethodGet
	}
	if parameters.Method != http.MethodGet && parameters.Method != http.MethodPost || parameters.SendContext && parameters.Method != http.MethodPost {
		return parameters, errInvalidCurlParameters
	}
	for name, pointer := range parameters.Query {
		if len(name) == 0 || len(name) > 128 || len(pointer) > 256 || !strings.HasPrefix(pointer, "/") {
			return parameters, errInvalidCurlParameters
		}
	}
	return parameters, nil
}

func IsCurlTool(id string) bool { return id == CurlPreDeploy || id == CurlPostDeploy }

func curlTool(id string) Tool {
	phase := "pre_plan"
	if id == CurlPostDeploy {
		phase = "post_apply"
	}
	return Tool{ID: "curl", Phase: phase, Retry: "unsafe", Definition: steps.Definition{Name: "Curl", Version: "1"}}
}

type curlDeployment struct {
	ID            string `json:"id"`
	OrgID         string `json:"org_id"`
	EnvironmentID string `json:"environment_id"`
	RunnerID      string `json:"runner_id"`
	Mode          string `json:"mode"`
}

type curlContext struct {
	Deployment curlDeployment  `json:"deployment"`
	Manifest   json.RawMessage `json:"manifest"`
	Outputs    json.RawMessage `json:"outputs,omitempty"`
}

func (p CurlParameters) buildRequest(ctx context.Context, request Request, outputs []byte) (*http.Request, error) {
	endpoint, err := url.Parse(p.URL)
	if err != nil {
		return nil, errInvalidCurlParameters
	}
	var body io.Reader
	if p.SendContext || len(p.Query) != 0 {
		data, err := json.Marshal(curlContext{
			Deployment: curlDeployment{ID: request.ID, OrgID: request.OrgID, EnvironmentID: request.EnvironmentID, RunnerID: request.RunnerID, Mode: request.Mode},
			Manifest:   request.Manifest, Outputs: outputs,
		})
		if err != nil || len(data) > 4<<20 {
			return nil, errInvalidCurlParameters
		}
		if err = addCurlQuery(endpoint, p.Query, data); err != nil {
			return nil, err
		}
		if p.SendContext {
			body = bytes.NewReader(data)
		}
	}
	result, err := http.NewRequestWithContext(ctx, p.Method, endpoint.String(), body)
	if err != nil {
		return nil, errInvalidCurlParameters
	}
	if p.SendContext {
		result.Header.Set("Content-Type", "application/json")
	}
	return result, nil
}

func addCurlQuery(endpoint *url.URL, pointers map[string]string, data []byte) error {
	if len(pointers) == 0 {
		return nil
	}
	values, err := url.ParseQuery(endpoint.RawQuery)
	if err != nil {
		return errInvalidCurlParameters
	}
	var document any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err = decoder.Decode(&document); err != nil {
		return errInvalidCurlParameters
	}
	for name, pointer := range pointers {
		value, ok := curlJSONPointer(document, pointer)
		if !ok {
			return errInvalidCurlParameters
		}
		text, ok := value.(string)
		if !ok {
			encoded, err := json.Marshal(value)
			if err != nil || len(encoded) > 4096 {
				return errInvalidCurlParameters
			}
			text = string(encoded)
		}
		if len(text) > 4096 {
			return errInvalidCurlParameters
		}
		values.Set(name, text)
	}
	endpoint.RawQuery = values.Encode()
	if len(endpoint.String()) > 8192 {
		return errInvalidCurlParameters
	}
	return nil
}

func curlJSONPointer(value any, pointer string) (any, bool) {
	remaining, ok := strings.CutPrefix(pointer, "/")
	if !ok {
		return nil, false
	}
	for _, raw := range strings.Split(remaining, "/") {
		if strings.Contains(strings.NewReplacer("~0", "", "~1", "").Replace(raw), "~") {
			return nil, false
		}
		key := strings.NewReplacer("~1", "/", "~0", "~").Replace(raw)
		switch object := value.(type) {
		case map[string]any:
			var found bool
			if value, found = object[key]; !found {
				return nil, false
			}
		case []any:
			index, err := strconv.Atoi(key)
			if err != nil || index < 0 || index >= len(object) || strconv.Itoa(index) != key {
				return nil, false
			}
			value = object[index]
		default:
			return nil, false
		}
	}
	return value, true
}

// ExecuteCurl returns a fixed code. It never forwards endpoint or response data
// into rollout progress, even when net/http returns an error containing the URL.
func ExecuteCurl(ctx context.Context, input Request, parameters CurlParameters, outputs []byte) string {
	request, err := parameters.buildRequest(ctx, input, outputs)
	if err != nil {
		return "curl_context_invalid"
	}
	// A fresh HTTP/1 connection and no redirects avoid the client's automatic
	// request replay paths. The rollout commits the only attempt before calling us.
	transport := &http.Transport{
		DisableKeepAlives:      true,
		DisableCompression:     true,
		MaxResponseHeaderBytes: 16 << 10,
		Protocols:              new(http.Protocols),
	}
	transport.Protocols.SetHTTP1(true)
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	response, err := client.Do(request) // #nosec G704 -- recipe authors are delegated egress through the Runner capability.
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		if response != nil {
			_ = response.Body.Close()
		}
		return "curl_timed_out"
	}
	if err != nil {
		return "curl_outcome_unknown"
	}
	_ = response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "curl_http_error"
	}
	return ""
}
