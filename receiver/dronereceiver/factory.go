package dronereceiver

import (
	"context"

	"github.com/grafana/grafana-ci-otel-collector/receiver/dronereceiver/internal/metadata"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/config/confighttp"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/receiver"
	"go.opentelemetry.io/collector/scraper"
	"go.opentelemetry.io/collector/scraper/scraperhelper"
)

const (
	defaultBindEndpoint = "0.0.0.0:3333"
	defaultPath         = "/drone/webhook"
)

func createDefaultConfig() component.Config {
	cfg := scraperhelper.NewDefaultControllerConfig()

	return &Config{
		ControllerConfig:     cfg,
		MetricsBuilderConfig: metadata.NewDefaultMetricsBuilderConfig(),
		ServerConfig:         defaultServerConfig(),
		Path:                 defaultPath,
		Secret:               "",
	}
}

func NewFactory() receiver.Factory {
	return receiver.NewFactory(
		metadata.Type,
		createDefaultConfig,
		receiver.WithTraces(newTracesReceiver, metadata.TracesStability),
		receiver.WithMetrics(newMetricsReceiver, metadata.MetricsStability),
		receiver.WithLogs(newLogsReceiver, metadata.LogsStability))
}

func newTracesReceiver(_ context.Context, set receiver.Settings, cfg component.Config, consumer consumer.Traces) (receiver.Traces, error) {
	rCfg := cfg.(*Config)
	var err error

	r := receivers.GetOrAdd(cfg, func() component.Component {
		var rcv component.Component
		rcv, err = newReceiver(set, rCfg)
		return rcv
	})
	if err != nil {
		return nil, err
	}

	r.Unwrap().(*droneReceiver).tracesConsumer = consumer
	return r, nil
}

func newMetricsReceiver(_ context.Context, set receiver.Settings, rConf component.Config, consumer consumer.Metrics) (receiver.Metrics, error) {
	cfg := rConf.(*Config)

	ns := newDroneScraper(set, cfg)
	scraper, err := scraper.NewMetrics(ns.scrape)

	if err != nil {
		return nil, err
	}

	return scraperhelper.NewMetricsController(
		&cfg.ControllerConfig, set, consumer,
		scraperhelper.AddMetricsScraper(metadata.Type, scraper),
	)
}

func newLogsReceiver(_ context.Context, set receiver.Settings, cfg component.Config, consumer consumer.Logs) (receiver.Logs, error) {
	rCfg := cfg.(*Config)
	var err error

	r := receivers.GetOrAdd(cfg, func() component.Component {
		var rcv component.Component
		rcv, err = newReceiver(set, rCfg)
		return rcv
	})
	if err != nil {
		return nil, err
	}

	r.Unwrap().(*droneReceiver).logsConsumer = consumer
	return r, nil
}

// the receiver is able to handle all types of data, we only create one instance per ID
var receivers = NewSharedComponents()

// defaultServerConfig starts from confighttp's defaults (keep-alive idle
// timeout, write and read-header timeouts) so the public webhook endpoint
// doesn't hold idle connections open forever, then sets our bind endpoint.
func defaultServerConfig() confighttp.ServerConfig {
	serverConfig := confighttp.NewDefaultServerConfig()
	serverConfig.NetAddr.Endpoint = defaultBindEndpoint
	return serverConfig
}
