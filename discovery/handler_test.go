package discovery

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ricoberger/script_exporter/config"

	"github.com/stretchr/testify/require"
)

func TestHandler(t *testing.T) {
	t.Run("should return targets", func(t *testing.T) {
		var c = config.Config{
			Scripts: []config.Script{{
				Name:    "test",
				Command: []string{"test"},
			}},
		}

		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://localhost:9469/dicovery", nil)
		w := httptest.NewRecorder()

		Handler(w, req, &c, nil, "", "", "", "")

		res := w.Result()
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)

		require.NoError(t, err)
		require.Equal(t, res.StatusCode, http.StatusOK)
		require.Equal(t, "[{\"targets\":[\"localhost:9469\"],\"labels\":{\"__metrics_path__\":\"/probe\",\"__param_params\":\"\",\"__param_script\":\"test\",\"__scheme__\":\"http\"}}]", string(data))
	})

	t.Run("should use discovery configuration", func(t *testing.T) {
		var c = config.Config{
			Scripts: []config.Script{{
				Name:    "test",
				Command: []string{"test"},
				Discovery: config.Discovery{
					Params:         map[string]string{"seconds": "5"},
					ScrapeInterval: "10s",
					ScrapeTimeout:  "5s",
				},
			}},
		}

		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://localhost:9469/dicovery", nil)
		w := httptest.NewRecorder()

		Handler(w, req, &c, nil, "", "", "", "")

		res := w.Result()
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)

		require.NoError(t, err)
		require.Equal(t, res.StatusCode, http.StatusOK)
		require.Equal(t, "[{\"targets\":[\"localhost:9469\"],\"labels\":{\"__metrics_path__\":\"/probe\",\"__param_params\":\"seconds\",\"__param_script\":\"test\",\"__param_seconds\":\"5\",\"__scheme__\":\"http\",\"__scrape_interval__\":\"10s\",\"__scrape_timeout__\":\"5s\"}}]", string(data))
	})

	t.Run("should use discovery flags", func(t *testing.T) {
		var c = config.Config{
			Scripts: []config.Script{{
				Name:    "test",
				Command: []string{"test"},
			}},
		}

		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://localhost:9469/dicovery", nil)
		w := httptest.NewRecorder()

		Handler(w, req, &c, nil, "script_exporter", "9999", "https", "/prefix")

		res := w.Result()
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)

		require.NoError(t, err)
		require.Equal(t, res.StatusCode, http.StatusOK)
		require.Equal(t, "[{\"targets\":[\"script_exporter:9999\"],\"labels\":{\"__metrics_path__\":\"/prefix/probe\",\"__param_params\":\"\",\"__param_script\":\"test\",\"__scheme__\":\"https\"}}]", string(data))
	})

	t.Run("should use default port", func(t *testing.T) {
		var c = config.Config{
			Scripts: []config.Script{{
				Name:    "test",
				Command: []string{"test"},
			}},
		}

		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://script_exporter/dicovery", nil)
		w := httptest.NewRecorder()

		Handler(w, req, &c, nil, "", "", "", "")

		res := w.Result()
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)

		require.NoError(t, err)
		require.Equal(t, res.StatusCode, http.StatusOK)
		require.Equal(t, "[{\"targets\":[\"script_exporter:9469\"],\"labels\":{\"__metrics_path__\":\"/probe\",\"__param_params\":\"\",\"__param_script\":\"test\",\"__scheme__\":\"http\"}}]", string(data))
	})

	t.Run("should handle IPv6 hosts", func(t *testing.T) {
		var c = config.Config{
			Scripts: []config.Script{{
				Name:    "test",
				Command: []string{"test"},
			}},
		}

		for _, tc := range []struct {
			name          string
			host          string
			discoveryHost string
			expected      string
		}{
			{name: "host with port", host: "[2001:db8::1]:9469", expected: "[2001:db8::1]:9469"},
			{name: "host without port", host: "[2001:db8::1]", expected: "[2001:db8::1]:9469"},
			{name: "discovery host", host: "localhost:9469", discoveryHost: "2001:db8::1", expected: "[2001:db8::1]:9469"},
			{name: "bracketed discovery host", host: "localhost:9469", discoveryHost: "[2001:db8::1]", expected: "[2001:db8::1]:9469"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://localhost:9469/discovery", nil)
				req.Host = tc.host
				w := httptest.NewRecorder()

				Handler(w, req, &c, nil, tc.discoveryHost, "", "", "")

				res := w.Result()
				defer res.Body.Close()
				data, err := io.ReadAll(res.Body)
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, res.StatusCode)

				var targets []target
				require.NoError(t, json.Unmarshal(data, &targets))
				require.Len(t, targets, 1)
				require.Equal(t, []string{tc.expected}, targets[0].Targets)
			})
		}
	})

	t.Run("should sort discovery params deterministically", func(t *testing.T) {
		var c = config.Config{
			Scripts: []config.Script{{
				Name:    "test",
				Command: []string{"test"},
				Discovery: config.Discovery{
					Params: map[string]string{
						"zebra":  "1",
						"alpha":  "2",
						"middle": "3",
					},
				},
			}},
		}

		for range 10 {
			req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://localhost:9469/discovery", nil)
			w := httptest.NewRecorder()

			Handler(w, req, &c, nil, "", "", "", "")

			res := w.Result()
			data, err := io.ReadAll(res.Body)
			res.Body.Close()
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, res.StatusCode)

			var targets []target
			require.NoError(t, json.Unmarshal(data, &targets))
			require.Len(t, targets, 1)
			require.Equal(t, "alpha,middle,zebra", targets[0].Labels["__param_params"])
			require.Equal(t, "2", targets[0].Labels["__param_alpha"])
			require.Equal(t, "3", targets[0].Labels["__param_middle"])
			require.Equal(t, "1", targets[0].Labels["__param_zebra"])
		}
	})
}
