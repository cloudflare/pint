package checks

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cloudflare/pint/internal/diags"
	"github.com/cloudflare/pint/internal/discovery"
	"github.com/cloudflare/pint/internal/output"
	"github.com/cloudflare/pint/internal/parser/source"
	"github.com/cloudflare/pint/internal/promapi"

	promParser "github.com/prometheus/prometheus/promql/parser"
)

const (
	AlertsAbsentCheckName    = "alerts/absent"
	AlertsAbsentCheckDetails = `When Prometheus restarts, it can evaluate this rule before the target is scraped.
Until the first scrape completes, ` + "`absent()`" + ` returns a result and triggers a false positive alert.
Adding a ` + "`for`" + ` duration of at least twice the scrape interval gives Prometheus time to scrape the target before firing.`
)

func NewAlertsAbsentCheck(prom *promapi.FailoverGroup) AlertsAbsentCheck {
	return AlertsAbsentCheck{
		prom:     prom,
		instance: fmt.Sprintf("%s(%s)", AlertsAbsentCheckName, prom.Name()),
	}
}

type AlertsAbsentCheck struct {
	prom     *promapi.FailoverGroup
	instance string
}

func (c AlertsAbsentCheck) Meta() CheckMeta {
	return CheckMeta{
		States: []discovery.ChangeType{
			discovery.Noop,
			discovery.Added,
			discovery.Modified,
			discovery.Moved,
		},
		Online:        true,
		AlwaysEnabled: false,
	}
}

func (c AlertsAbsentCheck) String() string {
	return c.instance
}

func (c AlertsAbsentCheck) Reporter() string {
	return AlertsAbsentCheckName
}

func (c AlertsAbsentCheck) Check(ctx context.Context, entry *discovery.Entry, _ []*discovery.Entry) (problems []Problem) {
	if entry.Rule.AlertingRule == nil {
		return problems
	}

	if entry.Rule.AlertingRule.Expr.SyntaxError() != nil {
		return problems
	}

	src := entry.Rule.AlertingRule.Expr.Source()
	absentSources := make([]*source.Source, 0, len(src))
	for _, s := range src {
		if s.Operation() != "absent" {
			continue
		}
		absentSources = append(absentSources, s)
	}

	if len(absentSources) == 0 {
		return problems
	}

	cfg, err := c.prom.Config(ctx, 0).Wait()
	if err != nil {
		if errors.Is(err, promapi.ErrUnsupported) {
			c.prom.DisableCheck(promapi.APIPathConfig, c.Reporter())
			return problems
		}
		problems = append(problems, problemFromError(err, entry.Rule, c.Reporter(), c.prom.Name(), Warning))
		return problems
	}

	if entry.Rule.AlertingRule.For != nil && entry.Rule.AlertingRule.For.ParseError != nil {
		return problems
	}

	var forVal time.Duration
	if entry.Rule.AlertingRule.For != nil {
		forVal = entry.Rule.AlertingRule.For.Value
	}

	for _, s := range absentSources {
		var summary string

		call, _ := source.MostOuterOperation[*promParser.Call](s)
		if s.ReturnInfo.AlwaysReturns {
			problems = append(problems, Problem{
				Anchor:   AnchorAfter,
				Lines:    entry.Rule.AlertingRule.Expr.Value.Pos.Lines(),
				Reporter: c.Reporter(),
				Summary:  "never firing alert",
				Details:  "",
				Severity: Warning,
				Diagnostics: []diags.Diagnostic{
					{
						Message:     "Query passed inside `absent()` will always return some results, so absent will never return anything.",
						Pos:         entry.Rule.AlertingRule.Expr.Value.Pos,
						Expr:        entry.Rule.AlertingRule.Expr.Query().Expr,
						FirstColumn: int(call.PosRange.Start) + 1,
						LastColumn:  int(call.PosRange.End),
						Kind:        diags.Issue,
					},
				},
			})
		}

		if forVal >= cfg.Config.Global.ScrapeInterval*2 {
			continue
		}

		var dgs []diags.Diagnostic
		scrapeInterval := output.HumanizeDuration(cfg.Config.Global.ScrapeInterval)
		if forVal > 0 {
			summary = "absent() based alert with insufficient for"
			dgs = []diags.Diagnostic{
				{
					Message:     "Alert uses `absent()` with a `for` duration shorter than 2x the scrape interval, which can trigger false positives when Prometheus restarts.",
					Pos:         entry.Rule.AlertingRule.Expr.Value.Pos,
					Expr:        entry.Rule.AlertingRule.Expr.Query().Expr,
					FirstColumn: int(call.PosRange.Start) + 1,
					LastColumn:  int(call.PosRange.End),
					Kind:        diags.Issue,
				},
				{
					Message:     fmt.Sprintf("Set `for` to at least 2x the scrape interval (`%s`).", scrapeInterval),
					Pos:         entry.Rule.AlertingRule.For.Pos,
					Expr:        nil,
					FirstColumn: 1,
					LastColumn:  entry.Rule.AlertingRule.For.Pos.Len(),
					Kind:        diags.Issue,
				},
			}
		} else {
			summary = "absent() based alert without for"
			dgs = []diags.Diagnostic{
				{
					Message: fmt.Sprintf("Alert uses `absent()` without a `for` duration, which can trigger false positives when Prometheus restarts. Set `for` to at least 2x the scrape interval (`%s`).",
						scrapeInterval),
					Pos:         entry.Rule.AlertingRule.Expr.Value.Pos,
					Expr:        entry.Rule.AlertingRule.Expr.Query().Expr,
					FirstColumn: int(call.PosRange.Start) + 1,
					LastColumn:  int(call.PosRange.End),
					Kind:        diags.Issue,
				},
			}
		}

		problems = append(problems, Problem{
			Anchor:      AnchorAfter,
			Lines:       entry.Rule.AlertingRule.Expr.Value.Pos.Lines(),
			Reporter:    c.Reporter(),
			Summary:     summary,
			Details:     AlertsAbsentCheckDetails,
			Severity:    Warning,
			Diagnostics: dgs,
		})
	}

	return problems
}
