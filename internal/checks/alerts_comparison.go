package checks

import (
	"context"

	"github.com/cloudflare/pint/internal/diags"
	"github.com/cloudflare/pint/internal/discovery"
)

const (
	ComparisonCheckName    = "alerts/comparison"
	ComparisonCheckDetails = `Prometheus alerting rules fire one alert for each result returned by the query.
Unless you want an alert to always fire, add a comparison operator (for example ` + "`up == 0`" + ` or ` + "`rate(error_total[2m]) > 0`" + `) so the query only returns results when the alert condition is met.`
	ComparisonCheckBoolDetails = `Prometheus alerting rules fire one alert for each result returned by the query.
The [bool modifier](https://prometheus.io/docs/prometheus/latest/querying/operators/#comparison-binary-operators) makes a comparison return ` + "`0`" + ` or ` + "`1`" + ` instead of filtering out non-matching series, so every input series produces a result.
Remove the ` + "`bool`" + ` modifier or add another comparison (for example ` + "`== 1`" + `) so the query only returns results when the alert condition is met.`
)

func NewComparisonCheck() ComparisonCheck {
	return ComparisonCheck{}
}

type ComparisonCheck struct{}

func (c ComparisonCheck) Meta() CheckMeta {
	return CheckMeta{
		States: []discovery.ChangeType{
			discovery.Noop,
			discovery.Added,
			discovery.Modified,
			discovery.Moved,
		},
		Online:        false,
		AlwaysEnabled: false,
	}
}

func (c ComparisonCheck) String() string {
	return ComparisonCheckName
}

func (c ComparisonCheck) Reporter() string {
	return ComparisonCheckName
}

func (c ComparisonCheck) Check(_ context.Context, entry *discovery.Entry, _ []*discovery.Entry) (problems []Problem) {
	if entry.Rule.AlertingRule == nil {
		return problems
	}

	if entry.Rule.AlertingRule.Expr.SyntaxError() != nil {
		return problems
	}

	expr := entry.Rule.Expr()
	srcs := expr.Source()
	var msg, details string
	for _, src := range srcs {
		if src.DeadInfo != nil {
			continue
		}
		if len(src.Unless) > 0 {
			continue
		}
		for _, s := range src.Joins {
			if s.DeadInfo == nil && s.Src.Condition.Present {
				goto NEXT
			}
		}
		if src.Operation() == "absent" || src.Operation() == "absent_over_time" {
			continue
		}

		switch {
		case src.ReturnInfo.AlwaysReturns && !src.Condition.Present:
			if len(srcs) == 1 {
				msg = "This query will always return a result and so this alert will always fire."
			} else {
				msg = "If other parts of this query don't return anything then this part will always return a result and so this alert will fire."
			}
			details = ComparisonCheckDetails
		case src.ReturnInfo.IsReturnBool:
			msg = "This comparison uses the `bool` modifier, so it always returns a value (`0` or `1`) and this alert will always fire."
			details = ComparisonCheckBoolDetails
		case !src.Condition.Present:
			msg = "This query doesn't have any condition and so this alert will always fire if it matches anything."
			details = ComparisonCheckDetails
		default:
			msg = ""
		}

		if msg != "" {
			problems = append(problems, Problem{
				Anchor:   AnchorAfter,
				Lines:    entry.Rule.AlertingRule.Expr.Value.Pos.Lines(),
				Reporter: c.Reporter(),
				Summary:  "always firing alert",
				Details:  details,
				Severity: Warning,
				Diagnostics: []diags.Diagnostic{
					{
						Message:     msg,
						Pos:         entry.Rule.AlertingRule.Expr.Value.Pos,
						Expr:        expr.Query().Expr,
						FirstColumn: int(src.Position.Start) + 1,
						LastColumn:  int(src.Position.End),
						Kind:        diags.Issue,
					},
				},
			})
		}
	NEXT:
	}

	return problems
}
