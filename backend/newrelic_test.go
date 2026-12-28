package main

import (
	"data-entry-app/db"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/newrelic/go-agent/v3/newrelic"
)

type offlineTransport struct{}

func (offlineTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("offline test transport")
}

func TestNewRelicDisabledWhenLicenseKeyUnset(t *testing.T) {
	for _, key := range []string{"", "   ", "\t\n"} {
		t.Run("key="+key, func(t *testing.T) {
			env := map[string]string{
				"NEW_RELIC_LICENSE_KEY": key,
				"NEW_RELIC_APP_NAME":    "custom-app",
			}
			nrApp, err := initNewRelicFromEnv(func(k string) string { return env[k] })
			if err != nil {
				t.Fatalf("expected nil error when disabled, got %v", err)
			}
			if nrApp != nil {
				nrApp.Shutdown(0)
				t.Fatal("expected nil Application when NEW_RELIC_LICENSE_KEY is unset/empty")
			}
		})
	}
}

func TestNewRelicEnabledWithFreeTierGuardrails(t *testing.T) {
	testLicenseKey := strings.Repeat("a", 40)

	cases := []struct {
		name        string
		envAppName  string
		wantAppName string
	}{
		{name: "default app name", envAppName: "", wantAppName: defaultNewRelicAppName},
		{name: "custom app name", envAppName: "homelab-data-entry", wantAppName: "homelab-data-entry"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{
				"NEW_RELIC_LICENSE_KEY": testLicenseKey,
				"NEW_RELIC_APP_NAME":    tc.envAppName,
			}

			var captured newrelic.Config
			nrApp, err := initNewRelicFromEnv(
				func(k string) string { return env[k] },
				func(cfg *newrelic.Config) {
					cfg.Transport = offlineTransport{}
					captured = *cfg
				},
			)
			if err != nil {
				t.Fatalf("initNewRelicFromEnv failed: %v", err)
			}
			if nrApp == nil {
				t.Fatal("expected non-nil Application when NEW_RELIC_LICENSE_KEY is set")
			}
			defer nrApp.Shutdown(0)

			if !captured.Enabled {
				t.Error("expected Enabled=true")
			}
			if captured.AppName != tc.wantAppName {
				t.Errorf("AppName = %q, want %q", captured.AppName, tc.wantAppName)
			}
			if captured.License != testLicenseKey {
				t.Error("expected License to match NEW_RELIC_LICENSE_KEY")
			}
			if captured.ApplicationLogging.Enabled || captured.ApplicationLogging.Forwarding.Enabled {
				t.Error("expected ApplicationLogging and log forwarding to be disabled")
			}
			if captured.InfiniteTracing.TraceObserver.Host != "" {
				t.Errorf("expected InfiniteTracing disabled, got host %q", captured.InfiniteTracing.TraceObserver.Host)
			}
			if captured.Profiling.Enabled {
				t.Error("expected Profiling to be disabled")
			}
			if !captured.DistributedTracer.Enabled {
				t.Error("expected DistributedTracer to be enabled")
			}
			if captured.TransactionEvents.MaxSamplesStored != newRelicMaxTransactionEvents {
				t.Errorf("TransactionEvents.MaxSamplesStored = %d, want %d", captured.TransactionEvents.MaxSamplesStored, newRelicMaxTransactionEvents)
			}
			if captured.SpanEvents.MaxSamplesStored != newRelicMaxSpanEvents {
				t.Errorf("SpanEvents.MaxSamplesStored = %d, want %d", captured.SpanEvents.MaxSamplesStored, newRelicMaxSpanEvents)
			}
			if captured.CustomInsightsEvents.MaxSamplesStored != newRelicMaxCustomEvents {
				t.Errorf("CustomInsightsEvents.MaxSamplesStored = %d, want %d", captured.CustomInsightsEvents.MaxSamplesStored, newRelicMaxCustomEvents)
			}
			if captured.DatastoreTracer.RawQuery.Enabled || captured.DatastoreTracer.QueryParameters.Enabled {
				t.Error("expected SQL raw query and query parameter capture to be disabled")
			}
			for _, attr := range excludedRequestHeaders {
				if !slices.Contains(captured.Attributes.Exclude, attr) {
					t.Errorf("expected %q in Attributes.Exclude, got %v", attr, captured.Attributes.Exclude)
				}
			}
		})
	}
}

func TestNewRelicMiddlewareHandlesRequestsOffline(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	database, err := db.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })

	env := map[string]string{
		"NEW_RELIC_LICENSE_KEY": strings.Repeat("b", 40),
	}
	nrApp, err := initNewRelicFromEnv(
		func(k string) string { return env[k] },
		func(cfg *newrelic.Config) {
			cfg.Transport = offlineTransport{}
		},
	)
	if err != nil {
		t.Fatalf("initNewRelicFromEnv failed: %v", err)
	}
	defer nrApp.Shutdown(0)

	app := newApp(nrApp)
	code, _ := do(t, app, "GET", "/api/schemas?token=secret", "", func(r *http.Request) {
		r.Header.Set("Authorization", "Bearer top-secret")
		r.Header.Set("Cookie", "session=secret")
	})
	if code != fiber.StatusOK {
		t.Fatalf("GET /api/schemas with APM middleware: got %d, want 200", code)
	}
	code, _ = do(t, app, "GET", "/api/schemas/missing", "")
	if code != fiber.StatusNotFound {
		t.Fatalf("GET /api/schemas/missing with APM middleware: got %d, want 404", code)
	}
}

func TestFilterRequestHeadersRedactsSecrets(t *testing.T) {
	raw := [][2]string{
		{"Authorization", "Bearer secret"},
		{"proxy-authorization", "Basic secret"},
		{"COOKIE", "sid=123"},
		{"X-API-Key", "k-secret"},
		{"Accept", "application/json"},
		{"Traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"},
	}
	filtered := filterRequestHeaders(func(fn func(key, value []byte)) {
		for _, kv := range raw {
			fn([]byte(kv[0]), []byte(kv[1]))
		}
	})

	for _, secretHeader := range []string{"Authorization", "Proxy-Authorization", "Cookie", "X-Api-Key"} {
		if filtered.Get(secretHeader) != "" {
			t.Errorf("expected %s to be stripped, got %q", secretHeader, filtered.Get(secretHeader))
		}
	}
	if filtered.Get("Accept") != "application/json" {
		t.Errorf("Accept = %q, want application/json", filtered.Get("Accept"))
	}
	if filtered.Get("Traceparent") == "" {
		t.Error("expected Traceparent header to be preserved for distributed tracing")
	}
}
