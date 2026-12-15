package checks_test

import (
	"testing"

	"github.com/cloudflare/pint/internal/checks"
	"github.com/cloudflare/pint/internal/promapi"
)

func newLabelsReservedCheck(_ *promapi.FailoverGroup) checks.RuleChecker {
	return checks.NewLabelsReservedCheck()
}

func TestLabelsReservedCheck(t *testing.T) {
	testCases := []checkTest{
		{
			description: "checks labels when expr has a syntax error",
			content:     "- record: foo\n  expr: sum(foo) without(\n  labels:\n    __type__: counter\n",
			checker:     newLabelsReservedCheck,
			prometheus:  noProm,
			problems:    true,
		},
		{
			description: "no labels",
			content:     "- alert: foo\n  expr: up == 0\n",
			checker:     newLabelsReservedCheck,
			prometheus:  noProm,
		},
		{
			description: "regular rule labels",
			content:     "- alert: foo\n  expr: up == 0\n  labels:\n    job: api\n    severity: critical\n",
			checker:     newLabelsReservedCheck,
			prometheus:  noProm,
		},
		{
			description: "alerting rule with __type__ and __unit__ labels",
			content:     "- alert: foo\n  expr: up == 0\n  labels:\n    __type__: counter\n    __unit__: seconds\n",
			checker:     newLabelsReservedCheck,
			prometheus:  noProm,
			problems:    true,
		},
		{
			description: "recording rule with __type__ and __unit__ labels",
			content:     "- record: foo\n  expr: up\n  labels:\n    __type__: counter\n    __unit__: seconds\n",
			checker:     newLabelsReservedCheck,
			prometheus:  noProm,
			problems:    true,
		},
		{
			description: "rule with custom double underscore label",
			content:     "- alert: foo\n  expr: up == 0\n  labels:\n    __custom__: value\n",
			checker:     newLabelsReservedCheck,
			prometheus:  noProm,
			problems:    true,
		},
		{
			description: "group labels with reserved labels",
			content: `groups:
- name: mygroup
  labels:
    __type__: counter
    __unit__: seconds
  rules:
  - record: foo
    expr: up
`,
			checker:    newLabelsReservedCheck,
			prometheus: noProm,
			problems:   true,
		},
		{
			description: "group labels with regular labels",
			content: `groups:
- name: mygroup
  labels:
    team: sre
  rules:
  - alert: foo
    expr: up == 0
`,
			checker:    newLabelsReservedCheck,
			prometheus: noProm,
		},
	}
	runTests(t, testCases)
}
