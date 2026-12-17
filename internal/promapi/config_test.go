package promapi_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.nhat.io/httpmock"

	"github.com/cloudflare/pint/internal/promapi"
)

func TestConfig(t *testing.T) {
	type testCaseT struct {
		ctx      func(t *testing.T) context.Context
		mock     httpmock.Mocker
		errCheck func(t *testing.T, err error)
		name     string
		// err is the expected error message, %s is replaced with the server URI.
		err         string
		cfg         promapi.PrometheusConfig
		timeout     time.Duration
		useFailover bool
	}

	defaults := promapi.PrometheusConfig{
		Global: promapi.ConfigSectionGlobal{
			ScrapeInterval:     time.Minute,
			ScrapeTimeout:      time.Second * 10,
			EvaluationInterval: time.Minute,
			ExternalLabels:     nil,
		},
	}

	testCases := []testCaseT{
		{
			name:    "default config",
			timeout: time.Second,
			cfg:     defaults,
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml":"global:\n  {}\n"}}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "1m",
			timeout: time.Second,
			cfg:     defaults,
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml":"global:\n  scrape_interval: 1m\n"}}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "30s",
			timeout: time.Second,
			cfg: promapi.PrometheusConfig{
				Global: promapi.ConfigSectionGlobal{
					ScrapeInterval:     time.Second * 30,
					ScrapeTimeout:      time.Second * 10,
					EvaluationInterval: time.Minute,
					ExternalLabels:     nil,
				},
			},
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml":"global:\n  scrape_interval: 30s\n"}}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "connection timeout",
			timeout: time.Millisecond * 10,
			ctx: func(t *testing.T) context.Context {
				ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond*10)
				t.Cleanup(cancel)
				return ctx
			},
			errCheck: func(t *testing.T, err error) {
				t.Helper()
				require.EqualError(t, err, "connection timeout")
			},
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					Run(func(r *http.Request) ([]byte, error) {
						<-r.Context().Done()
						return nil, nil
					}).
					UnlimitedTimes()
			}),
		},
		{
			name:    "500 error",
			timeout: time.Second,
			errCheck: func(t *testing.T, err error) {
				t.Helper()
				require.EqualError(t, err, "server_error: 500 Internal Server Error")
			},
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnCode(http.StatusInternalServerError).
					Return("fake error\n").
					UnlimitedTimes()
			}),
		},
		{
			name:    "invalid YAML",
			timeout: time.Second,
			errCheck: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorContains(t, err, "failed to decode config data in")
			},
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml":"invalid yaml"}}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "empty YAML",
			timeout: time.Second,
			err:     "failed to decode config data in %s response: yaml: no documents in stream",
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml":""}}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "multi-document YAML",
			timeout: time.Second,
			err:     "failed to decode config data in %s response: yaml: expected single document, found multiple",
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml":"global: {}\n---\nglobal: {}\n"}}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "YAML syntax error",
			timeout: time.Second,
			err: "failed to decode config data in %s response: " +
				"yaml: while parsing a flow node: did not find expected node content at line 3",
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml":"global:\n  scrape_interval: [\n"}}`).
					UnlimitedTimes()
			}),
		},
		{
			// YAML reader errors have no line number.
			name:    "YAML with a control character",
			timeout: time.Second,
			err: "failed to decode config data in %s response: " +
				"yaml: control characters are not allowed (value: 1)",
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml":"global: \u0001\n"}}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "YAML value with wrong type",
			timeout: time.Second,
			err: "failed to decode config data in %s response: " +
				"yaml: cannot construct !!str `foo` into time.Duration at line 2",
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml":"global:\n  scrape_interval: foo\n"}}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "YAML with multiple values with wrong type",
			timeout: time.Second,
			err: "failed to decode config data in %s response: " +
				"yaml: cannot construct !!str `foo` into time.Duration at line 2\n" +
				"yaml: cannot construct !!str `bar` into time.Duration at line 3",
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml":"global:\n  scrape_interval: foo\n  scrape_timeout: bar\n"}}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "invalid JSON",
			timeout: time.Second,
			errCheck: func(t *testing.T, err error) {
				t.Helper()
				require.EqualError(t, err, `bad_response: JSON parse error: jsontext: invalid character '}' after object name (expecting ':') within "/data/yaml" after offset 34`)
			},
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"success","data":{"yaml"}}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "API error with message",
			timeout: time.Second,
			errCheck: func(t *testing.T, err error) {
				t.Helper()
				require.EqualError(t, err, "bad_data: custom error message")
			},
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"error","errorType":"bad_data","error":"custom error message"}`).
					UnlimitedTimes()
			}),
		},
		{
			name:    "API error without message",
			timeout: time.Second,
			errCheck: func(t *testing.T, err error) {
				t.Helper()
				require.EqualError(t, err, "bad_data: empty response object")
			},
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"error","errorType":"bad_data"}`).
					UnlimitedTimes()
			}),
		},
		{
			name:        "context cancelled",
			timeout:     time.Second,
			useFailover: true,
			ctx: func(t *testing.T) context.Context {
				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				return ctx
			},
			errCheck: func(t *testing.T, err error) {
				t.Helper()
				require.EqualError(t, err, "context canceled")
			},
			mock: httpmock.New(func(_ *httpmock.Server) {}),
		},
		{
			name:        "failover returns non-retryable error",
			timeout:     time.Second,
			useFailover: true,
			errCheck: func(t *testing.T, err error) {
				t.Helper()
				require.EqualError(t, err, "bad_data: custom error message")
			},
			mock: httpmock.New(func(s *httpmock.Server) {
				s.ExpectGet(promapi.APIPathConfig).
					ReturnHeader("Content-Type", "application/json").
					Return(`{"status":"error","errorType":"bad_data","error":"custom error message"}`).
					UnlimitedTimes()
			}),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			srv := tc.mock(t)

			prom := promapi.NewPrometheus("test", srv.URL(), "", nil, tc.timeout, 1, 100, 0, nil)

			ctx := t.Context()
			if tc.ctx != nil {
				ctx = tc.ctx(t)
			}

			var cfg *promapi.ConfigResult
			var err error
			if tc.useFailover {
				fg := promapi.NewFailoverGroup("test", srv.URL(), []*promapi.Prometheus{prom}, true, "up", nil, nil, nil)
				reg := prometheus.NewRegistry()
				fg.StartWorkers(reg)
				defer fg.Close(reg)

				cfg, err = fg.Config(ctx, 0).Wait()
			} else {
				prom.StartWorkers()
				cfg, err = prom.Config(ctx, time.Minute)
			}

			switch {
			case tc.err != "":
				require.EqualError(t, err, fmt.Sprintf(tc.err, srv.URL()))
			case tc.errCheck != nil:
				tc.errCheck(t, err)
			default:
				require.NoError(t, err)
				require.Equal(t, tc.cfg, cfg.Config)
			}
		})
	}
}

func TestConfigHeaders(t *testing.T) {
	type testCaseT struct {
		config     map[string]string
		request    map[string]string
		shouldFail bool
	}

	testCases := []testCaseT{
		{
			config:  nil,
			request: nil,
		},
		{
			config:     nil,
			request:    map[string]string{"X-Foo": "bar"},
			shouldFail: true,
		},
		{
			config:  map[string]string{"X-Foo": "bar", "X-Bar": "foo"},
			request: map[string]string{"X-Foo": "bar", "X-Bar": "foo"},
		},
	}

	for i, tc := range testCases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				for k, v := range tc.request {
					if tc.shouldFail {
						assert.NotEqual(t, r.Header.Get(k), v)
					} else {
						assert.Equal(t, r.Header.Get(k), v)
					}
				}
				w.WriteHeader(http.StatusOK)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"status":"success","data":{"yaml":"global:\n  scrape_interval: 30s\n"}}`))
			}))
			t.Cleanup(srv.Close)

			fg := promapi.NewFailoverGroup("test", srv.URL, []*promapi.Prometheus{
				promapi.NewPrometheus("test", srv.URL, "", tc.config, time.Second, 1, 100, 0, nil),
			}, true, "up", nil, nil, nil)

			reg := prometheus.NewRegistry()
			fg.StartWorkers(reg)
			defer fg.Close(reg)

			_, err := fg.Config(t.Context(), 0).Wait()
			require.NoError(t, err)
		})
	}
}
