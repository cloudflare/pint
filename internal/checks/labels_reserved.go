package checks

import (
	"context"
	"fmt"
	"strings"

	"github.com/prometheus/common/model"

	"github.com/cloudflare/pint/internal/diags"
	"github.com/cloudflare/pint/internal/discovery"
)

const (
	LabelsReservedCheckName = "labels/reserved"

	LabelsReservedCheckDetails = "Prometheus removes the `__type__` and `__unit__` labels from alert labels and from `ALERTS` and `ALERTS_FOR_STATE` series.\n" +
		"Recording rules overwrite them with metric metadata."

	LabelsReservedConventionDetails = "Prometheus reserves label names starting with `__` for internal use.\n" +
		"Using them in rules can conflict with labels managed by Prometheus."
)

func NewLabelsReservedCheck() LabelsReservedCheck {
	return LabelsReservedCheck{}
}

type LabelsReservedCheck struct{}

func (c LabelsReservedCheck) Meta() CheckMeta {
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

func (c LabelsReservedCheck) String() string {
	return LabelsReservedCheckName
}

func (c LabelsReservedCheck) Reporter() string {
	return LabelsReservedCheckName
}

func (c LabelsReservedCheck) Check(_ context.Context, entry *discovery.Entry, _ []*discovery.Entry) (problems []Problem) {
	for _, label := range entry.Labels().Items {
		var msg, details string
		switch {
		case label.Key.Value == model.MetricTypeLabel || label.Key.Value == model.MetricUnitLabel:
			msg = fmt.Sprintf("`%s` is a reserved label. Prometheus sets it from metric metadata and removes it from alerts.", label.Key.Value)
			details = LabelsReservedCheckDetails
		case strings.HasPrefix(label.Key.Value, "__"):
			msg = fmt.Sprintf("`%s` is a reserved label. Label names starting with `__` are reserved for internal use.", label.Key.Value)
			details = LabelsReservedConventionDetails
		default:
			continue
		}

		problems = append(problems, Problem{
			Anchor: AnchorAfter,
			Lines: diags.LineRange{
				First: label.Key.Pos.Lines().First,
				Last:  label.Value.Pos.Lines().Last,
			},
			Reporter: c.Reporter(),
			Summary:  "reserved label",
			Details:  details,
			Severity: Warning,
			Diagnostics: []diags.Diagnostic{
				{
					Message:     msg,
					Pos:         label.Key.Pos,
					Expr:        nil,
					FirstColumn: 1,
					LastColumn:  len(label.Key.Value),
					Kind:        diags.Issue,
				},
			},
		})
	}

	return problems
}
