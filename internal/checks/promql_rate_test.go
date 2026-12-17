package checks_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"

	"github.com/cloudflare/pint/internal/checks"
	"github.com/cloudflare/pint/internal/discovery"
	"github.com/cloudflare/pint/internal/parser"
	"github.com/cloudflare/pint/internal/promapi"
)

func newRateCheck(prom *promapi.FailoverGroup) checks.RuleChecker {
	return checks.NewRateCheck(prom)
}

func TestRateCheck(t *testing.T) {
	testCases := []checkTest{
		{
			description: "ignores rules with syntax errors",
			content:     "- record: foo\n  expr: sum(foo) without(\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
		},
		{
			description: "rate < 2x scrape_interval",
			content:     "- record: foo\n  expr: rate(foo[1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", "max(count_over_time(foo[5m]))"},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 5),
					}},
				},
			},
		},
		{
			description: "rate < 4x scrape_interval",
			content:     "- record: foo\n  expr: rate(foo[3m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			description: "rate with subquery",
			content:     "- record: foo\n  expr: rate(foo[5m:1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
			},
		},
		{
			description: "rate == 4x scrape interval",
			content:     "- record: foo\n  expr: rate(foo[2m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 30s\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			description: "irate < 2x scrape_interval",
			content:     "- record: foo\n  expr: irate(foo[1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", "max(count_over_time(foo[5m]))"},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 5),
					}},
				},
			},
		},
		{
			description: "deriv < 2x scrape_interval",
			content:     "- record: foo\n  expr: deriv(foo[1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", "max(count_over_time(foo[5m]))"},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 5),
					}},
				},
			},
		},
		{
			description: "deriv == 2x scrape_interval",
			content:     "- record: foo\n  expr: deriv(foo[2m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
			},
		},
		{
			description: "rate wrapped in clamp_min < 2x scrape_interval",
			content:     "- record: foo\n  expr: clamp_min(rate(foo[1m]), 0)\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", "max(count_over_time(foo[5m]))"},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 5),
					}},
				},
			},
		},
		{
			description: "irate < 3x scrape_interval",
			content:     "- record: foo\n  expr: irate(foo[2m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			description: "irate{__name__} > 3x scrape_interval",
			content: `
- record: foo
  expr: irate({__name__="foo"}[5m])
`,
			checker:    newRateCheck,
			prometheus: newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			description: "irate{__name__=~} > 3x scrape_interval",
			content: `
- record: foo
  expr: irate({__name__=~"(foo|bar)_total"}[5m])
`,
			checker:    newRateCheck,
			prometheus: newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			description: "irate{__name__} < 3x scrape_interval",
			content: `
- record: foo
  expr: irate({__name__="foo"}[2m])
`,
			checker:    newRateCheck,
			prometheus: newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			description: "irate{__name__=~} < 3x scrape_interval",
			content: `
- record: foo
  expr: irate({__name__=~"(foo|bar)_total"}[2m])
`,
			checker:    newRateCheck,
			prometheus: newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			description: "irate == 3x scrape interval",
			content:     "- record: foo\n  expr: irate(foo[3m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			description: "valid range selector",
			content:     "- record: foo\n  expr: foo[1m]\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
			},
		},
		{
			description: "nested invalid rate",
			content:     "- record: foo\n  expr: sum(rate(foo[3m])) / sum(rate(bar[1m]))\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", "max(count_over_time(bar[5m]))"},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 5),
					}},
				},
			},
		},
		{
			description: "500 error from Prometheus API",
			content:     "- record: foo\n  expr: rate(foo[5m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  respondWithInternalError(),
				},
			},
		},
		{
			description: "invalid status",
			content:     "- record: foo\n  expr: rate(foo[5m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  respondWithBadData(),
				},
			},
		},
		{
			description: "invalid YAML",
			content:     "- record: foo\n  expr: rate(foo[5m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:::\nglobal:{}{}{}\n"},
				},
			},
		},
		{
			description: "connection refused",
			content:     "- record: foo\n  expr: rate(foo[5m])\n",
			checker:     newRateCheck,
			prometheus: func(_ string) *promapi.FailoverGroup {
				return simpleProm("prom", "http://127.0.0.1:1111", time.Second, true)
			},
			problems: true,
		},
		{
			description: "irate == 3 x default 1m",
			content:     "- record: foo\n  expr: irate(foo[3m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global: {}\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			description: "metadata error",
			content:     "- record: foo\n  expr: rate(foo{job=\"xxx\"}[1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp:  respondWithInternalError(),
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", `max(count_over_time(foo{job="xxx"}[5m]))`},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 5),
					}},
				},
			},
		},
		{
			description: "empty metadata response",
			content:     "- record: foo\n  expr: rate(foo{job=\"xxx\"}[5m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp:  metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			description: "metadata unsupported",
			content:     "- record: foo\n  expr: rate(foo{job=\"xxx\"}[1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp:  httpResponse{code: http.StatusNotFound, body: "Not Found"},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", `max(count_over_time(foo{job="xxx"}[5m]))`},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 5),
					}},
				},
			},
		},
		{
			description: "rate(gauge) < 2x scrape interval",
			content:     "- record: foo\n  expr: rate(foo{job=\"xxx\"}[1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "gauge"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", `max(count_over_time(foo{job="xxx"}[5m]))`},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 5),
					}},
				},
			},
		},
		{
			// increase() adjusts for counter resets like rate() does,
			// so calling it on a gauge must be reported.
			description: "increase(gauge)",
			content:     "- record: foo\n  expr: increase(foo[5m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "gauge"}},
					}},
				},
			},
		},
		{
			// increase() on a counter with a valid range is correct usage.
			description: "increase(counter)",
			content:     "- record: foo\n  expr: increase(foo[5m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			// increase() needs at least two samples, same as rate().
			description: "increase < 2x scrape_interval",
			content:     "- record: foo\n  expr: increase(foo[1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", "max(count_over_time(foo[5m]))"},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 5),
					}},
				},
			},
		},
		{
			// Reports no problem when the observed sample interval is shorter
			// than the global default and fits at least 2 samples.
			description: "rate < 2x global scrape_interval but actual interval is smaller",
			content:     "- record: foo\n  expr: rate(foo{job=\"fast\"}[1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", `max(count_over_time(foo{job="fast"}[5m]))`},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 20),
					}},
				},
			},
		},
		{
			// Reports a bug when the observed sample interval is shorter than
			// the global default but still too large for the time range.
			description: "rate < 2x global scrape_interval and < 2x actual interval",
			content:     "- record: foo\n  expr: rate(foo{job=\"fast\"}[30s])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", `max(count_over_time(foo{job="fast"}[5m]))`},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 15),
					}},
				},
			},
		},
		{
			// Reports a warning when no series exist to measure the actual
			// sample interval.
			description: "rate < 2x global scrape_interval with no series",
			content:     "- record: foo\n  expr: rate(foo[1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", "max(count_over_time(foo[5m]))"},
					},
					resp: vectorResponse{samples: model.Vector{}},
				},
			},
		},
		{
			// Reports a warning when the sample interval query fails.
			description: "rate < 2x global scrape_interval with query error",
			content:     "- record: foo\n  expr: rate(foo[1m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", "max(count_over_time(foo[5m]))"},
					},
					resp: respondWithInternalError(),
				},
			},
		},
		{
			// Strips offset and @ modifiers before the sample interval query.
			description: "rate with offset < 2x global scrape_interval",
			content:     "- record: foo\n  expr: rate(foo[1m] offset 5m)\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", "max(count_over_time(foo[5m]))"},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 20),
					}},
				},
			},
		},
		{
			// Keeps sub-second observed intervals above zero.
			description: "rate < 2x global scrape_interval with sub-second actual interval",
			content:     "- record: foo\n  expr: rate(foo[500ms])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireQueryPath,
						formCond{"query", "max(count_over_time(foo[5m]))"},
					},
					resp: vectorResponse{samples: model.Vector{
						generateSampleWithValue(map[string]string{}, 750),
					}},
				},
			},
		},
		{
			description: "rate(counter)  / rate(gauge)",
			content:     "- record: foo\n  expr: rate(foo_c[2m]) / rate(bar_g[2m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo_c"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo_c": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "bar_g"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"bar_g": {{Type: "gauge"}},
					}},
				},
			},
		},
		{
			description: "rate(unknown)",
			content:     "- record: foo\n  expr: rate(foo[2m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "unknown"}},
					}},
				},
			},
		},
		{
			description: "rate(foo) / rate(foo) / sum(rate(foo))",
			content:     "- record: foo\n  expr: rate(foo[2m]) / rate(foo[2m]) / sum(rate(foo[2m]))\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "gauge"}},
					}},
				},
			},
		},
		{
			description: "removed recording rule is ignored for rate over sum",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     parseWithState("- record: my:sum\n  expr: sum(foo)\n", discovery.Removed),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"my:sum": {{Type: "counter"}},
					}},
				},
			},
		},
		{
			description: "rate_over_sum",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo)\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "counter"}},
					}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			description: "rate_over_sum_error",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo)\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo"},
					},
					resp: respondWithInternalError(),
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			description: "rate_over_sum_on_gauge",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo)\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "gauge"}},
					}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			description: "sum_over_rate",
			content:     "- alert: my alert\n  expr: sum(my:rate:5m)\n",
			entries:     mustParseContent("- record: my:rate:5m\n  expr: rate(foo[5m])\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
			},
		},
		{
			description: "sum_over_rate / ignore entry with PathError",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     []*discovery.Entry{{PathError: errors.New("mock error")}},
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			description: "sum_over_rate / ignore entry with rule error",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries: []*discovery.Entry{
				{
					Rule: parser.Rule{
						Error: parser.ParseError{
							Err: errors.New("mock error"),
						},
					},
				},
			},
			checker:    newRateCheck,
			prometheus: newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			description: "sum(rate(sum)) / sum(rate(sum))",
			content: `
- alert: Plexi_Worker_High_Signing_Latency
  expr: |
    sum(
      rate(global:response_time_sum{namespace!~"test[.].+"}[15m])
    ) by (environment, namespace)
    /
    sum(
      rate(global:response_time_count{namespace!~"test[.].+"}[15m])
    ) by (environment, namespace)
    > 3000
`,
			checker:    newRateCheck,
			prometheus: newSimpleProm,
			entries: mustParseContent(`
- record: global:response_time_sum
  expr: sum(response_time_sum:rate2m)
- record: response_time_sum:rate2m
  expr: rate(response_time_sum[2m])
`),
			problems: true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 53s\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			description: "config 404",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo)\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  httpResponse{code: http.StatusNotFound, body: "Not Found"},
				},
			},
		},
		{
			description: "metadata 404",
			content: `
- alert: Plexi_Worker_High_Signing_Latency
  expr: |
    sum(
      rate(global:response_time_sum{namespace!~"test[.].+"}[15m])
    ) by (environment, namespace)
    /
    sum(
      rate(global:response_time_count{namespace!~"test[.].+"}[15m])
    ) by (environment, namespace)
    > 3000
`,
			checker:    newRateCheck,
			prometheus: newSimpleProm,
			entries: mustParseContent(`
- record: global:response_time_sum
  expr: sum(response_time_sum:rate2m)
- record: response_time_sum:rate2m
  expr: rate(response_time_sum[2m])
`),
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 53s\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "global:response_time_sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "global:response_time_count"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "response_time_sum:rate2m"},
					},
					resp: sleepResponse{
						sleep: 100 * time.Millisecond,
						resp:  httpResponse{code: http.StatusNotFound, body: "Not Found"},
					},
				},
			},
		},
		{
			description: "rate over non aggregate",
			content:     "- alert: my alert\n  expr: rate(my:foo[5m])\n",
			entries:     mustParseContent("- record: my:foo\n  expr: foo / foo\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:foo"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			description: "rate(histogram)",
			content:     "- record: foo\n  expr: rate(foo[2m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "histogram"}},
					}},
				},
			},
		},
		{
			description: "rate(summary)",
			content:     "- record: foo\n  expr: rate(foo[2m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "summary"}},
					}},
				},
			},
		},
		{
			// Reports a bug when rate() runs on a gaugehistogram metric.
			description: "rate(gaugehistogram)",
			content:     "- record: foo\n  expr: rate(foo[2m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "gaugehistogram"}},
					}},
				},
			},
		},
		{
			// Reports a bug when rate() runs on an info metric.
			description: "rate(info)",
			content:     "- record: foo\n  expr: rate(foo[2m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "info"}},
					}},
				},
			},
		},
		{
			// Reports a bug when rate() runs on a stateset metric.
			description: "rate(stateset)",
			content:     "- record: foo\n  expr: rate(foo[2m])\n",
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{requireMetadataPath},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "stateset"}},
					}},
				},
			},
		},
		{
			description: "rate_over_sum / entry with syntax error in expr",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo) without(\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			description: "rate_over_sum / unknown type",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo)\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "unknown"}},
					}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			// Reports a bug when rate() runs on a sum of a histogram metric.
			description: "rate_over_sum / histogram",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo)\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			problems:    true,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "histogram"}},
					}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			// Reports no problem when rate() runs on a sum of a gaugehistogram metric.
			description: "rate_over_sum / gaugehistogram",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo)\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "gaugehistogram"}},
					}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			// Reports no problem when rate() runs on a sum of a summary metric.
			description: "rate_over_sum / summary",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo)\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "summary"}},
					}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			// Reports no problem when rate() runs on a sum of an info metric.
			description: "rate_over_sum / info",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo)\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "info"}},
					}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
		{
			// Reports no problem when rate() runs on a sum of a stateset metric.
			description: "rate_over_sum / stateset",
			content:     "- alert: my alert\n  expr: rate(my:sum[5m])\n",
			entries:     mustParseContent("- record: my:sum\n  expr: sum(foo)\n"),
			checker:     newRateCheck,
			prometheus:  newSimpleProm,
			mocks: []*prometheusMock{
				{
					conds: []requestCondition{requireConfigPath},
					resp:  configResponse{yaml: "global:\n  scrape_interval: 1m\n"},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "foo"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{
						"foo": {{Type: "stateset"}},
					}},
				},
				{
					conds: []requestCondition{
						requireMetadataPath,
						formCond{"metric", "my:sum"},
					},
					resp: metadataResponse{metadata: map[string][]v1.Metadata{}},
				},
			},
		},
	}
	runTests(t, testCases)
}
