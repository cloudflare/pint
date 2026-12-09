package promapi

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"

	"github.com/cloudflare/pint/internal/patterns"
)

func TestFailoverGroupIsEnabledForPath(t *testing.T) {
	mustAnchored := func(t *testing.T, raw []string) []patterns.AnchoredRegexp {
		t.Helper()
		out := make([]patterns.AnchoredRegexp, 0, len(raw))
		for _, s := range raw {
			re, err := patterns.NewAnchored(s)
			require.NoError(t, err)
			out = append(out, re)
		}
		return out
	}

	type testCaseT struct {
		name    string
		path    string
		include []string
		exclude []string
		enabled bool
	}

	testCases := []testCaseT{
		{
			name:    "no filters enables any path",
			path:    "rules/foo.yml",
			enabled: true,
		},
		{
			name:    "exclude only disables matching path",
			exclude: []string{"rules/excluded.yml"},
			path:    "rules/excluded.yml",
			enabled: false,
		},
		{
			name:    "exclude only enables non-matching path",
			exclude: []string{"rules/excluded.yml"},
			path:    "rules/allowed.yml",
			enabled: true,
		},
		{
			name:    "include only enables matching path",
			include: []string{"rules/foo.yml|rules/bar.yml"},
			path:    "rules/bar.yml",
			enabled: true,
		},
		{
			name:    "include only disables non-matching path",
			include: []string{"rules/foo.yml|rules/bar.yml"},
			path:    "rules/foo.yml.bak",
			enabled: false,
		},
		{
			name:    "exclude takes precedence over include",
			include: []string{"rules/.*"},
			exclude: []string{"rules/secret.yml"},
			path:    "rules/secret.yml",
			enabled: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fg := NewFailoverGroup(
				"test",
				"",
				nil,
				false,
				"up",
				mustAnchored(t, tc.include),
				mustAnchored(t, tc.exclude),
				nil,
			)
			require.Equal(t, tc.enabled, fg.IsEnabledForPath(tc.path))
		})
	}
}

func TestFailoverGroupStartWorkers(t *testing.T) {
	type testCaseT struct {
		name          string
		callTwice     bool
		expectStarted bool
	}

	testCases := []testCaseT{
		{
			name:          "starts workers on first call",
			callTwice:     false,
			expectStarted: true,
		},
		{
			name:          "idempotent on second call",
			callTwice:     true,
			expectStarted: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fg := &FailoverGroup{
				name:    "test",
				servers: []*Prometheus{},
			}
			reg := prometheus.NewRegistry()

			fg.StartWorkers(reg)
			require.Equal(t, tc.expectStarted, fg.started)

			if tc.callTwice {
				fg.StartWorkers(reg)
				require.Equal(t, tc.expectStarted, fg.started)
			}

			fg.Close(reg)
		})
	}
}

func TestFailoverGroupClose(t *testing.T) {
	type testCaseT struct {
		name       string
		startFirst bool
	}

	testCases := []testCaseT{
		{
			name:       "close on not started group is no-op",
			startFirst: false,
		},
		{
			name:       "close on started group",
			startFirst: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fg := &FailoverGroup{
				name:    "test",
				servers: []*Prometheus{},
			}
			reg := prometheus.NewRegistry()

			if tc.startFirst {
				fg.StartWorkers(reg)
				require.True(t, fg.started)
			}

			// Close should not panic regardless of started state
			require.NotPanics(t, func() {
				fg.Close(reg)
			})
		})
	}
}

func TestFailoverGroupCleanCache(t *testing.T) {
	type testCaseT struct {
		setup        func() *FailoverGroup
		name         string
		expectEmpty  bool
		expectPanics bool
	}

	testCases := []testCaseT{
		{
			name: "cleans stale cache entries",
			setup: func() *FailoverGroup {
				pastTime := time.Now().Add(-time.Hour)
				cache := newQueryCache(time.Nanosecond, func() time.Time { return pastTime })
				cache.set(1, nil, 0)
				cache.now = time.Now
				return &FailoverGroup{
					name:    "test",
					servers: []*Prometheus{{cache: cache}},
				}
			},
			expectEmpty:  true,
			expectPanics: false,
		},
		{
			name: "handles nil cache without panic",
			setup: func() *FailoverGroup {
				return &FailoverGroup{
					name:    "test",
					servers: []*Prometheus{{cache: nil}},
				}
			},
			expectEmpty:  false,
			expectPanics: false,
		},
		{
			name: "handles empty servers without panic",
			setup: func() *FailoverGroup {
				return &FailoverGroup{
					name:    "test",
					servers: []*Prometheus{},
				}
			},
			expectEmpty:  false,
			expectPanics: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fg := tc.setup()

			if tc.expectPanics {
				require.Panics(t, func() {
					fg.GC()
				})
			} else {
				require.NotPanics(t, func() {
					fg.GC()
				})
			}

			if tc.expectEmpty && len(fg.servers) > 0 && fg.servers[0].cache != nil {
				require.Empty(t, fg.servers[0].cache.entries)
			}
		})
	}
}
