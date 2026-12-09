package checks_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cloudflare/pint/internal/checks"
	"github.com/cloudflare/pint/internal/parser"
)

func TestTemplatedRegexpExpand(t *testing.T) {
	type testCaseT struct {
		input  string
		output string
		err    string
		rule   parser.Rule
	}

	testCases := []testCaseT{
		{
			input: "{{ xxx }}",
			rule:  parser.Rule{},
			err:   `template: regexp:1: function "xxx" not defined`,
		},
		{
			input: "{{ $xxx := yyy }}",
			rule:  parser.Rule{},
			err:   `template: regexp:1: function "yyy" not defined`,
		},
		{
			input: "{{nil}}",
			rule:  parser.Rule{},
			err:   `template: regexp:1:144: executing "regexp" at <nil>: nil is not a command`,
		},
		{
			input: "foo)(bar",
			rule:  parser.Rule{},
			err:   "error parsing regexp: unexpected ): `foo)(bar`",
		},
		{
			input:  "",
			rule:   parser.Rule{},
			output: "^(?:)$",
		},
		{
			input:  "foo",
			rule:   parser.Rule{},
			output: "^(?:foo)$",
		},
		{
			input:  "foo|bar",
			rule:   parser.Rule{},
			output: "^(?:foo|bar)$",
		},
		{
			input:  "(?m)foo",
			rule:   parser.Rule{},
			output: "^(?:(?m)foo)$",
		},
		{
			input:  "foo [a-z]+ bar",
			rule:   parser.Rule{},
			output: "^(?:foo [a-z]+ bar)$",
		},
		{
			input:  "for is {{ $for }}",
			rule:   newMustRule("- alert: foo\n  expr: foo\n  for: 5m\n"),
			output: "^(?:for is 5m)$",
		},
		{
			input:  "expr is {{ $expr }}",
			rule:   newMustRule("- alert: foo\n  expr: up == 0\n"),
			output: "^(?:expr is up == 0)$",
		},
		{
			input:  "expr is {{ $expr }}",
			rule:   newMustRule("- record: foo\n  expr: sum(up)\n"),
			output: "^(?:expr is sum(up))$",
		},
		{
			input:  "record is {{ $record }}!",
			rule:   newMustRule("- record: foo\n  expr: foo\n"),
			output: "^(?:record is foo!)$",
		},
		{
			input:  "label foo is {{ $labels.foo }}!",
			rule:   newMustRule("- record: foo\n  expr: foo\n  labels:\n    foo: bar\n"),
			output: "^(?:label foo is bar!)$",
		},
		{
			input:  "alert is {{ $alert }}",
			rule:   newMustRule("- record: foo\n  expr: foo\n  labels:\n    foo: bar\n"),
			output: "^(?:alert is )$",
		},
		{
			input:  "label foo is {{ $labels.bar }}!",
			rule:   newMustRule("- record: foo\n  expr: foo\n  labels:\n    foo: bar\n"),
			output: "^(?:label foo is !)$",
		},
		{
			input:  "label foo is {{ $labels.foo }}!",
			rule:   newMustRule("- alert: foo\n  expr: foo\n  labels:\n    foo: bar\n"),
			output: "^(?:label foo is bar!)$",
		},
		{
			input:  "annotation foo is {{ $labels.foo }}!",
			rule:   newMustRule("- alert: foo\n  expr: foo\n  labels:\n    foo: bar\n  annotations:\n    summary: test\n"),
			output: "^(?:annotation foo is bar!)$",
		},
		{
			input:  "annotation foo is {{ $labels.foo }}!",
			rule:   newMustRule("- alert: foo\n  expr: foo\n  annotations:\n    foo: bar\n"),
			output: "^(?:annotation foo is !)$",
		},
		{
			input:  "annotation foo is {{ $annotations.foo }}!",
			rule:   newMustRule("- alert: foo\n  expr: foo\n  annotations:\n    foo: bar\n"),
			output: "^(?:annotation foo is bar!)$",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			tr, err := checks.NewTemplatedRegexp(tc.input)
			if err != nil {
				require.EqualError(t, err, tc.err)
				return
			}

			re, err := tr.Expand(tc.rule)
			if err != nil {
				require.EqualError(t, err, tc.err)
				return
			}
			require.Empty(t, tc.err)
			require.Equal(t, tc.output, re.String())
		})
	}
}

func TestTemplatedRegexpMatch(t *testing.T) {
	type testCaseT struct {
		pattern    string
		shouldHit  []string
		shouldMiss []string
		rule       parser.Rule
		raw        bool
	}

	testCases := []testCaseT{
		{
			pattern:    "foo",
			shouldHit:  []string{"foo"},
			shouldMiss: []string{"", "fo", "foobar", "barfoo", "barfoobaz"},
		},
		{
			pattern:    "^foo$",
			shouldHit:  []string{"foo"},
			shouldMiss: []string{"foobar", "barfoo"},
		},
		{
			pattern:    "foo|bar",
			shouldHit:  []string{"foo", "bar"},
			shouldMiss: []string{"", "fo", "foobaz", "bazfoo", "barbaz", "bazbar", "foobar"},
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
			pattern:    "absent|absent_over_time",
			shouldHit:  []string{"absent", "absent_over_time"},
			shouldMiss: []string{"absent_foo", "my_absent_over_time", "rate"},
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
			pattern:    "a\\|b",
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
		{
			pattern:    "^(foo|bar)$",
			shouldHit:  []string{"foo", "bar"},
			shouldMiss: []string{"foobaz", "bazbar"},
		},
		{
			pattern:    "(?m)foo|bar",
			shouldHit:  []string{"foo", "bar"},
			shouldMiss: []string{"foo\nbar", "baz\nfoo"},
		},
		{
			pattern:    "{{ $labels.team }}|shared",
			rule:       newMustRule("- alert: foo\n  expr: up == 0\n  labels:\n    team: core\n"),
			shouldHit:  []string{"core", "shared"},
			shouldMiss: []string{"core_extra", "extra_shared", "other"},
		},
		{
			pattern:    "{{ $labels.teams }}",
			rule:       newMustRule("- alert: foo\n  expr: up == 0\n  labels:\n    teams: alpha|beta\n"),
			shouldHit:  []string{"alpha", "beta"},
			shouldMiss: []string{"alpha_extra", "extra_beta"},
		},
		{
			pattern:    "",
			shouldHit:  []string{""},
			shouldMiss: []string{"a", "foo"},
		},
		{
			pattern:    "foo|bar",
			raw:        true,
			shouldHit:  []string{"foo", "bar", "foobaz", "bazbar"},
			shouldMiss: []string{"", "baz"},
		},
	}

	for _, tc := range testCases {
		name := tc.pattern
		if tc.raw {
			name = "raw:" + name
		}
		t.Run(name, func(t *testing.T) {
			var (
				tr  *checks.TemplatedRegexp
				err error
			)
			if tc.raw {
				tr, err = checks.NewRawTemplatedRegexp(tc.pattern)
			} else {
				tr, err = checks.NewTemplatedRegexp(tc.pattern)
			}
			require.NoError(t, err)

			re, err := tr.Expand(tc.rule)
			require.NoError(t, err)

			for _, s := range tc.shouldHit {
				require.Truef(t, re.MatchString(s), "expected %q to match %q (compiled: %q)", s, tc.pattern, re.String())
			}
			for _, s := range tc.shouldMiss {
				require.Falsef(t, re.MatchString(s), "expected %q NOT to match %q (compiled: %q)", s, tc.pattern, re.String())
			}
		})
	}
}

func newMustRule(content string) parser.Rule {
	p := parser.NewParser(parser.DefaultOptions)
	file := p.Parse(strings.NewReader(content))
	if file.Error.Err != nil {
		panic(file.Error)
	}
	for _, group := range file.Groups {
		for _, rule := range group.Rules {
			return rule
		}
	}
	return parser.Rule{}
}
