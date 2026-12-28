package main

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/newrelic/go-agent/v3/newrelic"
)

const (
	defaultNewRelicAppName       = "data-entry"
	newRelicMaxTransactionEvents = 200
	newRelicMaxSpanEvents        = 200
	newRelicMaxCustomEvents      = 100
)

var excludedRequestHeaders = []string{
	"request.headers.authorization",
	"request.headers.proxy-authorization",
	"request.headers.cookie",
	"request.headers.x-api-key",
}

// initNewRelic initializes New Relic APM only when NEW_RELIC_LICENSE_KEY is set.
// When unset or empty, it returns (nil, nil) without starting the agent or making network calls.
func initNewRelic(opts ...newrelic.ConfigOption) (*newrelic.Application, error) {
	return initNewRelicFromEnv(os.Getenv, opts...)
}

func initNewRelicFromEnv(getenv func(string) string, opts ...newrelic.ConfigOption) (*newrelic.Application, error) {
	licenseKey := strings.TrimSpace(getenv("NEW_RELIC_LICENSE_KEY"))
	if licenseKey == "" {
		return nil, nil
	}

	appName := strings.TrimSpace(getenv("NEW_RELIC_APP_NAME"))
	if appName == "" {
		appName = defaultNewRelicAppName
	}

	configOpts := make([]newrelic.ConfigOption, 0, 1+len(opts))
	configOpts = append(configOpts, func(cfg *newrelic.Config) {
		cfg.AppName = appName
		cfg.License = licenseKey
		cfg.Enabled = true

		// Free-tier ingest guardrails: disable log forwarding, Infinite Tracing, and profiling.
		cfg.ApplicationLogging.Enabled = false
		cfg.ApplicationLogging.Forwarding.Enabled = false
		cfg.ApplicationLogging.Metrics.Enabled = false
		cfg.ApplicationLogging.LocalDecorating.Enabled = false
		cfg.InfiniteTracing.TraceObserver.Host = ""
		cfg.Profiling.Enabled = false

		// Lightweight distributed tracing with conservative per-harvest event caps.
		cfg.DistributedTracer.Enabled = true
		cfg.TransactionEvents.Enabled = true
		cfg.TransactionEvents.MaxSamplesStored = newRelicMaxTransactionEvents
		cfg.SpanEvents.Enabled = true
		cfg.SpanEvents.MaxSamplesStored = newRelicMaxSpanEvents
		cfg.CustomInsightsEvents.Enabled = true
		cfg.CustomInsightsEvents.MaxSamplesStored = newRelicMaxCustomEvents

		// Obfuscate SQL/queries and never capture credentials or sensitive headers.
		cfg.DatastoreTracer.RawQuery.Enabled = false
		cfg.DatastoreTracer.QueryParameters.Enabled = false
		cfg.Attributes.Exclude = append(cfg.Attributes.Exclude, excludedRequestHeaders...)
	})
	configOpts = append(configOpts, opts...)

	return newrelic.NewApplication(configOpts...)
}

func filterRequestHeaders(visit func(func(key, value []byte))) http.Header {
	hdr := make(http.Header)
	visit(func(k, v []byte) {
		key := http.CanonicalHeaderKey(string(k))
		switch key {
		case "Authorization", "Proxy-Authorization", "Cookie", "X-Api-Key":
			return
		}
		hdr.Add(key, string(v))
	})
	return hdr
}

func newRelicMiddleware(nrApp *newrelic.Application) fiber.Handler {
	return func(c *fiber.Ctx) error {
		txn := nrApp.StartTransaction(c.Method() + " " + c.Path())
		defer txn.End()

		u, _ := url.ParseRequestURI(c.OriginalURL())
		if u != nil {
			u.RawQuery = ""
		}
		txn.SetWebRequest(newrelic.WebRequest{
			Header:    filterRequestHeaders(c.Request().Header.VisitAll),
			URL:       u,
			Method:    c.Method(),
			Host:      string(c.Request().Host()),
			Transport: newrelic.TransportHTTP,
		})

		err := c.Next()

		if route := c.Route(); route != nil && route.Path != "" {
			txn.SetName(c.Method() + " " + route.Path)
		}

		status := c.Response().StatusCode()
		if err != nil {
			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) {
				status = fiberErr.Code
			} else if status < 400 {
				status = fiber.StatusInternalServerError
			}
		}
		txn.SetWebResponse(nil).WriteHeader(status)

		return err
	}
}
