package dronereceiver

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/config/confighttp"
	"go.opentelemetry.io/collector/confmap"
)

func TestValidate(t *testing.T) {
	t.Run("DroneConfig validation", func(t *testing.T) {
		t.Run("Fails when Drone host is not defined", func(t *testing.T) {
			cfg := Config{
				Secret: "secret",
				DroneConfig: DroneConfig{
					Token: "token",
				},
				ReposConfig: map[string][]string{
					"repo1": {"branch1", "branch2"},
				},
			}

			assert.Error(t, cfg.Validate())
		})

		t.Run("Fails when Drone token is not defined", func(t *testing.T) {
			cfg := Config{
				Secret: "secret",
				DroneConfig: DroneConfig{
					Host: "http://localhost:8080",
				},
				ReposConfig: map[string][]string{
					"repo1": {"branch1", "branch2"},
				},
			}

			assert.Error(t, cfg.Validate())
		})
	})

	t.Run("WebhookConfig validation", func(t *testing.T) {
		t.Run("Fails when Secret is not defined", func(t *testing.T) {
			cfg := Config{
				DroneConfig: DroneConfig{
					Token: "token",
					Host:  "http://localhost:8080",
				},
				ReposConfig: map[string][]string{
					"repo1": {"branch1", "branch2"},
				},
			}

			assert.Error(t, cfg.Validate())
		})
	})

	t.Run("ReposConfig validation", func(t *testing.T) {
		t.Run("Fails when no repo is  defined", func(t *testing.T) {
			cfg := Config{
				Secret: "secret",
				DroneConfig: DroneConfig{
					Token: "token",
					Host:  "http://localhost:8080",
				},
			}

			assert.Error(t, cfg.Validate())
		})

		t.Run("Fails when a repo contains no branches", func(t *testing.T) {
			cfg := Config{
				Secret: "secret",
				DroneConfig: DroneConfig{
					Token: "token",
					Host:  "http://localhost:8080",
				},
				ReposConfig: map[string][]string{
					"repo1": {},
				},
			}

			assert.Error(t, cfg.Validate())
		})

		t.Run("Fails when a repo contains duplicated branches", func(t *testing.T) {
			cfg := Config{
				Secret: "secret",
				DroneConfig: DroneConfig{
					Token: "token",
					Host:  "http://localhost:8080",
				},
				ReposConfig: map[string][]string{
					"repo1": {"branch1", "branch1"},
				},
			}

			assert.Error(t, cfg.Validate())
		})
	})

	t.Run("Succeeds when all required properties are defined", func(t *testing.T) {
		cfg := Config{
			DroneConfig: DroneConfig{
				Host:  "http://localhost:8080",
				Token: "token",
			},
			Secret: "secret",
			ReposConfig: map[string][]string{
				"repo1": {"branch1", "branch2"},
			},
		}

		assert.NoError(t, cfg.Validate())
	})
}

// TestLoadConfig decodes a config map the way the collector does, so it
// catches embedded-struct decoding bugs (e.g. confighttp.ServerConfig's old
// promoted Unmarshal silently dropping secret/path/drone/repos).
func TestLoadConfig(t *testing.T) {
	conf := confmap.NewFromStringMap(map[string]any{
		"endpoint": "localhost:9999",
		"path":     "/drone",
		"secret":   "mysecret",
		"drone": map[string]any{
			"token": "token",
			"host":  "http://drone.local",
		},
		"repos": map[string]any{
			"grafana/grafana": []any{"main"},
		},
	})

	cfg := NewFactory().CreateDefaultConfig().(*Config)
	require.NoError(t, conf.Unmarshal(cfg))
	require.NoError(t, cfg.Validate())

	assert.Equal(t, "localhost:9999", cfg.NetAddr.Endpoint)
	assert.Equal(t, "/drone", cfg.Path)
	assert.Equal(t, "mysecret", cfg.Secret)
	assert.Equal(t, "http://drone.local", cfg.DroneConfig.Host)
	assert.Equal(t, map[string][]string{"grafana/grafana": {"main"}}, cfg.ReposConfig)

	// Defaults from confighttp.NewDefaultServerConfig survive decoding.
	defaults := confighttp.NewDefaultServerConfig()
	assert.Equal(t, defaults.WriteTimeout, cfg.WriteTimeout)
	assert.Equal(t, defaults.ReadHeaderTimeout, cfg.ReadHeaderTimeout)
	assert.Equal(t, defaults.Keepalive, cfg.Keepalive)
}

func TestLoadConfig_RejectsUnknownKeys(t *testing.T) {
	conf := confmap.NewFromStringMap(map[string]any{"not_a_real_key": true})
	cfg := NewFactory().CreateDefaultConfig().(*Config)
	assert.Error(t, conf.Unmarshal(cfg))
}
