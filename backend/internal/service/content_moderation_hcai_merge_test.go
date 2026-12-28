package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Switching an HCAI endpoint must re-audit the same input, even if the legacy
// BaseURL/Model fields and the input hash have not changed.
func TestHCAIModerationEndpointSwitchDoesNotReuseCleanResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		score := 0.0
		if r.URL.Path == "/strict/v1/moderations" {
			score = 1
		}
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Results: []moderationAPIResult{{CategoryScores: map[string]float64{"violence": score}}},
		})
	}))
	defer server.Close()
	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.RecordNonHits = false
	cfg.ModerationEndpoints = []ContentModerationEndpoint{{
		ID: "hcai", Name: "HCAI", BaseURL: server.URL + "/lenient", Model: "test-model",
		APIKeys: []string{"test-key"}, Enabled: true,
	}}
	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	settings := &contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled: "true", SettingKeyContentModerationConfig: string(raw),
	}}
	svc := NewContentModerationService(settings, nil, nil, nil, nil, nil, nil, nil)
	svc.repo = &contentModerationTestRepo{}
	defer svc.Stop()
	input := ContentModerationCheckInput{
		UserID: 1, Protocol: ContentModerationProtocolOpenAIChat, Model: "test-model",
		Body: []byte(`{"messages":[{"role":"user","content":"same input"}]}`),
	}
	decision, err := svc.Check(context.Background(), input)
	require.NoError(t, err)
	require.True(t, decision.Allowed)

	endpoints := []UpdateContentModerationEndpoint{{
		ID: "hcai", Name: "HCAI", BaseURL: server.URL + "/strict", Model: "test-model", Enabled: true,
	}}
	_, err = svc.UpdateConfig(context.Background(), UpdateContentModerationConfigInput{ModerationEndpoints: &endpoints})
	require.NoError(t, err)
	decision, err = svc.Check(context.Background(), input)
	require.NoError(t, err)
	require.True(t, decision.Blocked, "a clean result from the previous endpoint cannot bypass the strict endpoint")
}

// Identical credentials on two independent endpoints must retain independent
// health state in the upstream compiled fast path.
func TestHCAIModerationCompiledTargetsKeepEndpointHealthIsolation(t *testing.T) {
	cfg := defaultContentModerationConfig()
	cfg.ModerationEndpoints = []ContentModerationEndpoint{
		{ID: "first", BaseURL: "https://first.invalid", APIKeys: []string{"same-test-key"}, Enabled: true},
		{ID: "second", BaseURL: "https://second.invalid", APIKeys: []string{"same-test-key"}, Enabled: true},
		{ID: "disabled", APIKeys: []string{"disabled-test-key"}, Enabled: false},
	}
	targets := cfg.moderationTargets()
	require.Len(t, targets, 2)
	svc := NewContentModerationService(nil, nil, nil, nil, nil, nil, nil, nil)
	svc.runtimeSnapshot.Store(&contentModerationRuntimeSnapshot{config: cfg, compiled: buildModerationCompiledScope(cfg)})
	svc.keyHealth[targets[0].healthID()] = &contentModerationKeyHealth{FrozenUntil: time.Now().Add(time.Hour)}
	for range 3 {
		target, ok := svc.nextUsableModerationTarget(cfg)
		require.True(t, ok)
		require.Equal(t, "second", target.Endpoint.ID)
	}
}

type hcaiBlockingMetricsRepo struct {
	contentModerationTestRepo
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (r *hcaiBlockingMetricsRepo) UpsertContentModerationNodeStatus(ctx context.Context, _ string, _ *ContentModerationRuntimeStatus) error {
	r.once.Do(func() { close(r.entered) })
	select {
	case <-r.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *hcaiBlockingMetricsRepo) ListContentModerationNodeStatuses(context.Context, time.Time) ([]ContentModerationNodeStatus, error) {
	return nil, nil
}

func TestHCAIModerationStopWaitsForClusterMetrics(t *testing.T) {
	repo := &hcaiBlockingMetricsRepo{entered: make(chan struct{}), release: make(chan struct{})}
	release := sync.OnceFunc(func() { close(repo.release) })
	defer release()
	cfg, err := json.Marshal(defaultContentModerationConfig())
	require.NoError(t, err)
	settings := &contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled: "false", SettingKeyContentModerationConfig: string(cfg),
	}}
	svc := NewContentModerationService(settings, repo, nil, nil, nil, nil, nil, nil)
	select {
	case <-repo.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("cluster metrics worker did not start")
	}
	done := stopInBackground(svc, 2)
	select {
	case <-done:
		t.Fatal("Stop returned while a cluster metrics report was in flight")
	case <-time.After(100 * time.Millisecond):
	}
	release()
	requireStopReturns(t, done, "service with cluster metrics")
}
