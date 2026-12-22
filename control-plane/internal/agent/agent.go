package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/cluster"
)

const maxResponseBytes = 16 << 10

type Config struct {
	ControlPlaneURL   string
	Token             string
	Registration      cluster.Registration
	HeartbeatInterval time.Duration
	HTTPClient        *http.Client
	OnHeartbeatError  func(error)
}

type Agent struct {
	baseURL           string
	token             string
	registration      cluster.Registration
	heartbeatInterval time.Duration
	client            *http.Client
	onHeartbeatError  func(error)
}

type HTTPError struct {
	StatusCode int
	Message    string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("control plane returned HTTP %d: %s", e.StatusCode, e.Message)
}

func New(config Config) (*Agent, error) {
	parsed, err := url.Parse(strings.TrimRight(strings.TrimSpace(config.ControlPlaneURL), "/"))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, errors.New("control plane URL must be an absolute HTTP or HTTPS URL")
	}
	if len(strings.TrimSpace(config.Token)) < 32 {
		return nil, errors.New("cluster agent token must contain at least 32 characters")
	}
	if err := cluster.ValidateRegistration(config.Registration); err != nil {
		return nil, fmt.Errorf("invalid cluster registration: %w", err)
	}
	if config.HeartbeatInterval <= 0 {
		config.HeartbeatInterval = 15 * time.Second
	}
	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{Timeout: 5 * time.Second}
	}
	return &Agent{
		baseURL:           strings.TrimRight(parsed.String(), "/"),
		token:             config.Token,
		registration:      config.Registration,
		heartbeatInterval: config.HeartbeatInterval,
		client:            config.HTTPClient,
		onHeartbeatError:  config.OnHeartbeatError,
	}, nil
}

func (a *Agent) Register(ctx context.Context) error {
	var response any
	err := a.post(ctx, "/v1/clusters/register", a.registration, &response)
	var statusErr *HTTPError
	if errors.As(err, &statusErr) && statusErr.StatusCode == http.StatusConflict {
		return a.Heartbeat(ctx)
	}
	return err
}

func (a *Agent) Heartbeat(ctx context.Context) error {
	update := cluster.Heartbeat{State: cluster.StateReady, Capacity: a.registration.Capacity}
	var response any
	path := "/v1/clusters/" + url.PathEscape(a.registration.ID) + "/heartbeat"
	return a.post(ctx, path, update, &response)
}

func (a *Agent) Run(ctx context.Context) error {
	if err := a.Register(ctx); err != nil {
		return fmt.Errorf("register cluster: %w", err)
	}
	ticker := time.NewTicker(a.heartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := a.Heartbeat(ctx); err != nil && a.onHeartbeatError != nil {
				a.onHeartbeatError(err)
			}
		}
	}
}

func (a *Agent) post(ctx context.Context, path string, input, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+a.token)

	response, err := a.client.Do(request)
	if err != nil {
		return fmt.Errorf("send request to control plane: %w", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("read control-plane response: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message := strings.TrimSpace(string(responseBody))
		if message == "" {
			message = http.StatusText(response.StatusCode)
		}
		return &HTTPError{StatusCode: response.StatusCode, Message: message}
	}
	if output != nil && len(responseBody) > 0 {
		if err := json.Unmarshal(responseBody, output); err != nil {
			return fmt.Errorf("decode control-plane response: %w", err)
		}
	}
	return nil
}
