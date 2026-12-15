package checks_test

import (
	"testing"

	"github.com/cloudflare/pint/internal/checks"
	"github.com/cloudflare/pint/internal/promapi"
)

func newSyntaxCheck(_ *promapi.FailoverGroup) checks.RuleChecker {
	return checks.NewSyntaxCheck()
}

func TestSyntaxCheck(t *testing.T) {
	testCases := []checkTest{
		{
			description: "valid recording rule",
			content:     "- record: foo\n  expr: sum(foo)\n",
			checker:     newSyntaxCheck,
			prometheus:  noProm,
		},
		{
			description: "valid alerting rule",
			content:     "- alert: foo\n  expr: sum(foo)\n",
			checker:     newSyntaxCheck,
			prometheus:  noProm,
		},
		{
			description: "no arguments for aggregate expression provided",
			content:     "- record: foo\n  expr: sum(\n",
			checker:     newSyntaxCheck,
			prometheus:  noProm,
			problems:    true,
		},
		{
			description: "unclosed left parenthesis",
			content:     "- record: foo\n  expr: sum(foo) by(",
			checker:     newSyntaxCheck,
			prometheus:  noProm,
			problems:    true,
		},
		{
			description: "info with empty data label selector",
			content:     "- record: foo\n  expr: info(foo, {})\n",
			checker:     newSyntaxCheck,
			prometheus:  noProm,
			problems:    true,
		},
		{
			description: "info with non-empty data label selector",
			content:     "- record: foo\n  expr: info(foo, {job=\"bar\"})\n",
			checker:     newSyntaxCheck,
			prometheus:  noProm,
		},
		// Rejects bool modifier on bitwise operators.
		{
			description: "bitwise operator with bool modifier",
			content:     "- record: foo\n  expr: 5 bitand bool 3\n",
			checker:     newSyntaxCheck,
			prometheus:  noProm,
			problems:    true,
		},
		// Accepts vector matching on bitwise operators.
		{
			description: "bitwise operator with vector matching",
			content:     "- record: foo\n  expr: foo bitand on(job) bar\n",
			checker:     newSyntaxCheck,
			prometheus:  noProm,
		},
		// Accepts bitand, bitor, and bitxor as metric and grouping label names.
		{
			description: "bitwise keywords as metric and grouping label names",
			content:     "- record: foo\n  expr: sum by (bitand, bitor, bitxor) (bitand)\n",
			checker:     newSyntaxCheck,
			prometheus:  noProm,
		},
	}
	runTests(t, testCases)
}
