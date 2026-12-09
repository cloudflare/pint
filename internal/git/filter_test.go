package git_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cloudflare/pint/internal/git"
	"github.com/cloudflare/pint/internal/patterns"
)

func mustAnchored(t *testing.T, s string) patterns.AnchoredRegexp {
	t.Helper()
	re, err := patterns.NewAnchored(s)
	require.NoError(t, err)
	return re
}

func TestPathFilterIsPathAllowed(t *testing.T) {
	type testCaseT struct {
		title   string
		path    string
		include []patterns.AnchoredRegexp
		exclude []patterns.AnchoredRegexp
		allowed bool
	}

	testCases := []testCaseT{
		{
			title:   "no filters - allow all",
			include: nil,
			exclude: nil,
			path:    "foo.txt",
			allowed: true,
		},
		{
			title:   "include only - path matches",
			include: []patterns.AnchoredRegexp{mustAnchored(t, `.*\.yaml`)},
			exclude: nil,
			path:    "rules.yaml",
			allowed: true,
		},
		{
			title:   "include only - path does not match",
			include: []patterns.AnchoredRegexp{mustAnchored(t, `.*\.yaml`)},
			exclude: nil,
			path:    "rules.txt",
			allowed: false,
		},
		{
			title:   "exclude only - path matches exclude",
			include: nil,
			exclude: []patterns.AnchoredRegexp{mustAnchored(t, `vendor/.*`)},
			path:    "vendor/lib.go",
			allowed: false,
		},
		{
			title:   "exclude only - path does not match exclude",
			include: nil,
			exclude: []patterns.AnchoredRegexp{mustAnchored(t, `vendor/.*`)},
			path:    "main.go",
			allowed: true,
		},
		{
			title:   "include and exclude - path matches both",
			include: []patterns.AnchoredRegexp{mustAnchored(t, `.*\.go`)},
			exclude: []patterns.AnchoredRegexp{mustAnchored(t, `vendor/.*`)},
			path:    "vendor/lib.go",
			allowed: false,
		},
		{
			title:   "include and exclude - path matches include only",
			include: []patterns.AnchoredRegexp{mustAnchored(t, `.*\.go`)},
			exclude: []patterns.AnchoredRegexp{mustAnchored(t, `vendor/.*`)},
			path:    "main.go",
			allowed: true,
		},
		{
			title:   "include and exclude - path matches neither",
			include: []patterns.AnchoredRegexp{mustAnchored(t, `.*\.go`)},
			exclude: []patterns.AnchoredRegexp{mustAnchored(t, `vendor/.*`)},
			path:    "README.md",
			allowed: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.title, func(t *testing.T) {
			filter := git.NewPathFilter(tc.include, tc.exclude, nil)
			allowed := filter.IsPathAllowed(tc.path)
			require.Equal(t, tc.allowed, allowed)
		})
	}
}

func TestPathFilterIsRelaxed(t *testing.T) {
	type testCaseT struct {
		title   string
		path    string
		relaxed []patterns.AnchoredRegexp
		isMatch bool
	}

	testCases := []testCaseT{
		{
			title:   "no relaxed patterns",
			relaxed: nil,
			path:    "foo.txt",
			isMatch: false,
		},
		{
			title:   "path matches relaxed pattern",
			relaxed: []patterns.AnchoredRegexp{mustAnchored(t, `tests/.*`)},
			path:    "tests/foo.yaml",
			isMatch: true,
		},
		{
			title:   "path does not match relaxed pattern",
			relaxed: []patterns.AnchoredRegexp{mustAnchored(t, `tests/.*`)},
			path:    "rules/foo.yaml",
			isMatch: false,
		},
		{
			title:   "multiple relaxed patterns - matches first",
			relaxed: []patterns.AnchoredRegexp{mustAnchored(t, `tests/.*`), mustAnchored(t, `examples/.*`)},
			path:    "tests/foo.yaml",
			isMatch: true,
		},
		{
			title:   "multiple relaxed patterns - matches second",
			relaxed: []patterns.AnchoredRegexp{mustAnchored(t, `tests/.*`), mustAnchored(t, `examples/.*`)},
			path:    "examples/foo.yaml",
			isMatch: true,
		},
		{
			title:   "multiple relaxed patterns - matches none",
			relaxed: []patterns.AnchoredRegexp{mustAnchored(t, `tests/.*`), mustAnchored(t, `examples/.*`)},
			path:    "rules/foo.yaml",
			isMatch: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.title, func(t *testing.T) {
			filter := git.NewPathFilter(nil, nil, tc.relaxed)
			isMatch := filter.IsRelaxed(tc.path)
			require.Equal(t, tc.isMatch, isMatch)
		})
	}
}
