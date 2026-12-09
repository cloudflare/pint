package patterns_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cloudflare/pint/internal/patterns"
)

func TestCompileAnchored(t *testing.T) {
	type testCaseT struct {
		pattern    string
		err        string
		shouldHit  []string
		shouldMiss []string
	}

	testCases := []testCaseT{
		{
			pattern: "foo)(bar",
			err:     "error parsing regexp: unexpected ): `foo)(bar`",
		},
		{
			pattern:    "",
			shouldHit:  []string{""},
			shouldMiss: []string{"a", "foo"},
		},
		{
			pattern:    "foo",
			shouldHit:  []string{"foo"},
			shouldMiss: []string{"", "oo", "foobar", "barfoo", "barfoobaz"},
		},
		{
			pattern:    "^foo$",
			shouldHit:  []string{"foo"},
			shouldMiss: []string{"foobar", "barfoo"},
		},
		{
			pattern:    "foo|bar",
			shouldHit:  []string{"foo", "bar"},
			shouldMiss: []string{"", "oo", "foobaz", "bazfoo", "barbaz", "bazbar", "foobar"},
		},
		{
			pattern:    "(foo|bar)",
			shouldHit:  []string{"foo", "bar"},
			shouldMiss: []string{"foobaz", "bazbar", "foobar"},
		},
		{
			pattern:    "foo|bar|baz",
			shouldHit:  []string{"foo", "bar", "baz"},
			shouldMiss: []string{"foox", "xbar", "barx", "xbaz", "foobar"},
		},
		{
			pattern:    "foo.*|.*bar",
			shouldHit:  []string{"foo", "fooxxx", "bar", "xxxbar", "foobar"},
			shouldMiss: []string{"xfoo", "barx", "baz"},
		},
		{
			pattern:    "(?i)foo|bar",
			shouldHit:  []string{"foo", "FOO", "bar", "BAR"},
			shouldMiss: []string{"foox", "xbar"},
		},
		{
			pattern:    "(?m)foo|bar",
			shouldHit:  []string{"foo", "bar"},
			shouldMiss: []string{"foo\nbar", "baz\nfoo"},
		},
		{
			pattern:    `a\|b`,
			shouldHit:  []string{"a|b"},
			shouldMiss: []string{"a", "b", "a|bc", "xa|b"},
		},
		{
			pattern:    "[a|b]",
			shouldHit:  []string{"a", "|", "b"},
			shouldMiss: []string{"aa", "ab", "ax", "xb"},
		},
		{
			pattern:    "foo\nbar",
			shouldHit:  []string{"foo\nbar"},
			shouldMiss: []string{"foo", "bar", "foo\nbar\nbaz"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.pattern, func(t *testing.T) {
			re, err := patterns.CompileAnchored(tc.pattern)
			if tc.err != "" {
				require.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)

			for _, s := range tc.shouldHit {
				require.Truef(t, re.MatchString(s), "expected %q to match %q", s, tc.pattern)
			}
			for _, s := range tc.shouldMiss {
				require.Falsef(t, re.MatchString(s), "expected %q NOT to match %q", s, tc.pattern)
			}
		})
	}
}

func TestAnchoredRegexp(t *testing.T) {
	type testCaseT struct {
		pattern     string
		err         string
		jsonOutput  string
		subexpInput string
		subexpNames []string
		submatch    []string
		shouldHit   []string
		shouldMiss  []string
	}

	testCases := []testCaseT{
		{
			pattern: "foo)(bar",
			err:     "error parsing regexp: unexpected ): `foo)(bar`",
		},
		{
			pattern:     "foo",
			jsonOutput:  `["foo"]`,
			subexpInput: "foo",
			subexpNames: []string{""},
			submatch:    []string{"foo"},
			shouldHit:   []string{"foo"},
			shouldMiss:  []string{"foobar", "barfoo"},
		},
		{
			pattern:     "foo|bar",
			jsonOutput:  `["foo|bar"]`,
			subexpInput: "bar",
			subexpNames: []string{""},
			submatch:    []string{"bar"},
			shouldHit:   []string{"foo", "bar"},
			shouldMiss:  []string{"foobaz", "bazbar", "foobar"},
		},
		{
			pattern:     `(?P<name>\w+)\.ya?ml`,
			jsonOutput:  `["(?P<name>\\w+)\\.ya?ml"]`,
			subexpInput: "prom1.yaml",
			subexpNames: []string{"", "name"},
			submatch:    []string{"prom1.yaml", "prom1"},
			shouldHit:   []string{"prom1.yaml", "prom2.yml"},
			shouldMiss:  []string{"prom1.yaml.bak", "dir/prom1.yaml"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.pattern, func(t *testing.T) {
			re, err := patterns.NewAnchored(tc.pattern)
			if tc.err != "" {
				require.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.pattern, re.String())

			for _, s := range tc.shouldHit {
				require.Truef(t, re.MatchString(s), "expected %q to match %q", s, tc.pattern)
			}
			for _, s := range tc.shouldMiss {
				require.Falsef(t, re.MatchString(s), "expected %q NOT to match %q", s, tc.pattern)
			}

			require.Equal(t, tc.subexpNames, re.SubexpNames())
			require.Equal(t, tc.submatch, re.FindStringSubmatch(tc.subexpInput))

			rawJSON, err := json.Marshal([]patterns.AnchoredRegexp{re})
			require.NoError(t, err)
			require.JSONEq(t, tc.jsonOutput, string(rawJSON))
		})
	}
}

func TestNewLiteral(t *testing.T) {
	type testCaseT struct {
		input      string
		shouldHit  []string
		shouldMiss []string
	}

	testCases := []testCaseT{
		{
			input:      ".pint.hcl",
			shouldHit:  []string{".pint.hcl"},
			shouldMiss: []string{"apintxhcl", "dir/.pint.hcl", ".pint.hcl.bak"},
		},
		{
			input:      "a|b",
			shouldHit:  []string{"a|b"},
			shouldMiss: []string{"a", "b"},
		},
		{
			input:      `[a]+(b)?^$\`,
			shouldHit:  []string{`[a]+(b)?^$\`},
			shouldMiss: []string{"ab", "a", `[a]+(b)?^$\x`},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			re := patterns.NewLiteral(tc.input)
			require.Equal(t, tc.input, re.String())
			for _, s := range tc.shouldHit {
				require.Truef(t, re.MatchString(s), "expected %q to match %q", s, tc.input)
			}
			for _, s := range tc.shouldMiss {
				require.Falsef(t, re.MatchString(s), "expected %q NOT to match %q", s, tc.input)
			}
		})
	}
}
