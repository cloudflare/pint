package checks

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/cloudflare/pint/internal/diags"
	"github.com/cloudflare/pint/internal/discovery"
	"github.com/cloudflare/pint/internal/output"
	"github.com/cloudflare/pint/internal/parser"
	"github.com/cloudflare/pint/internal/parser/source"
	"github.com/cloudflare/pint/internal/promapi"

	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	promParser "github.com/prometheus/prometheus/promql/parser"
)

const (
	RateCheckName    = "promql/rate"
	RateCheckDetails = `The [rate](https://prometheus.io/docs/prometheus/latest/querying/functions/#rate), [irate](https://prometheus.io/docs/prometheus/latest/querying/functions/#irate), [increase](https://prometheus.io/docs/prometheus/latest/querying/functions/#increase), and [deriv](https://prometheus.io/docs/prometheus/latest/querying/functions/#deriv) functions have these requirements:

- The metric for ` + "`rate()`" + `, ` + "`irate()`" + `, or ` + "`increase()`" + ` must be a counter, histogram, or summary.
- The time range must include at least 2 samples.

The application that exports the metric sets the metric type.
Each scrape writes one sample, so the sample count depends on the scrape interval.
For example, if Prometheus scrapes a target every ` + "`1m`" + `, the time range must be at least ` + "`2m`" + `.
Scrape jobs and recording rule groups can override the global ` + "`scrape_interval`" + `.
If a time range is less than 2x the global ` + "`scrape_interval`" + `, pint queries Prometheus to measure the actual sample interval.`
)

func NewRateCheck(prom *promapi.FailoverGroup) RateCheck {
	return RateCheck{
		prom:         prom,
		minIntervals: 2,
		instance:     fmt.Sprintf("%s(%s)", RateCheckName, prom.Name()),
	}
}

type RateCheck struct {
	prom         *promapi.FailoverGroup
	instance     string
	minIntervals int
}

func (c RateCheck) Meta() CheckMeta {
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

func (c RateCheck) String() string {
	return c.instance
}

func (c RateCheck) Reporter() string {
	return RateCheckName
}

func (c RateCheck) Check(ctx context.Context, entry *discovery.Entry, entries []*discovery.Entry) (problems []Problem) {
	expr := entry.Rule.Expr()

	if expr.SyntaxError() != nil {
		return problems
	}

	cfg, err := c.prom.Config(ctx, 0).Wait()
	if err != nil {
		if errors.Is(err, promapi.ErrUnsupported) {
			c.prom.DisableCheck(promapi.APIPathConfig, c.Reporter())
			return problems
		}
		problems = append(problems, problemFromError(err, entry.Rule, c.Reporter(), c.prom.Name(), Bug))
		return problems
	}

	metadataNames := c.collectRateMetricNames(expr, entries)
	pending := make(map[string]*promapi.Request[*promapi.MetadataResult], len(metadataNames))
	for _, name := range metadataNames {
		pending[name] = c.prom.Metadata(ctx, name)
	}

	problems = append(problems, c.checkSources(ctx, entry.Rule, expr, entries, cfg, pending)...)
	return problems
}

func (c RateCheck) collectRateMetricNames(expr *parser.PromQLExpr, entries []*discovery.Entry) []string {
	seen := map[string]struct{}{}
	var names []string

	add := func(name string) {
		if _, ok := seen[name]; ok {
			return
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}

	for _, src := range expr.Source() {
		src.WalkSources(func(s *source.Source, _ *source.Join, _ *source.Unless) {
			call, found := findRateCall(s)
			// deriv() doesn't require a counter, skip metadata collection for it.
			if !found || call.Func.Name == "deriv" {
				return
			}
			// Skip subqueries like rate(foo[5m:1m]) — only collect names from range selectors.
			if _, ok := source.MostOuterOperation[*promParser.MatrixSelector](s); !ok {
				return
			}
			// We confirmed MatrixSelector above, which always wraps a VectorSelector.
			vs, _ := source.MostOuterOperation[*promParser.VectorSelector](s)
			add(vs.Name)
			for _, e := range entries {
				if e.State == discovery.Removed {
					continue
				}
				if e.PathError != nil {
					continue
				}
				if e.Rule.Error.Err != nil {
					continue
				}
				if e.Rule.RecordingRule != nil && e.Rule.RecordingRule.Expr.SyntaxError() == nil && e.Rule.RecordingRule.Record.Value == vs.Name {
					for _, rsrc := range e.Rule.RecordingRule.Expr.Source() {
						if rsrc.Type != source.AggregateSource {
							continue
						}
						if rvs, ok := source.MostOuterOperation[*promParser.VectorSelector](rsrc); ok {
							add(rvs.Name)
						}
					}
				}
			}
		})
	}

	return names
}

func (c RateCheck) checkSources(
	ctx context.Context,
	rule parser.Rule,
	expr *parser.PromQLExpr,
	entries []*discovery.Entry,
	cfg *promapi.ConfigResult,
	pending map[string]*promapi.Request[*promapi.MetadataResult],
) (problems []Problem) {
	done := map[string]struct{}{}

	for _, src := range expr.Source() {
		src.WalkSources(func(s *source.Source, _ *source.Join, _ *source.Unless) {
			call, ok := findRateCall(s)
			if !ok {
				return
			}

			m, ok := source.MostOuterOperation[*promParser.MatrixSelector](s)
			if !ok {
				return
			}

			// MatrixSelector always wraps a VectorSelector, so this can't fail.
			vs, _ := source.MostOuterOperation[*promParser.VectorSelector](s)

			if m.Range < cfg.Config.Global.ScrapeInterval*time.Duration(c.minIntervals) {
				if p := c.checkRangeDuration(ctx, expr, cfg, call, m, vs); p != nil {
					problems = append(problems, *p)
				}
			}

			// deriv() works on gauges, no need to check metric type via metadata.
			if call.Func.Name == "deriv" {
				return
			}

			if _, ok := done[vs.Name]; ok {
				return
			}
			done[vs.Name] = struct{}{}

			metadata, err := pending[vs.Name].Wait()
			if err != nil {
				if errors.Is(err, promapi.ErrUnsupported) {
					return
				}
				problems = append(problems, problemFromError(err, rule, c.Reporter(), c.prom.Name(), Bug))
				return
			}
			for _, md := range metadata.Metadata {
				switch md.Type {
				case v1.MetricTypeCounter,
					v1.MetricTypeHistogram,
					v1.MetricTypeSummary,
					v1.MetricTypeUnknown:
					continue
				case v1.MetricTypeGauge,
					v1.MetricTypeGaugeHistogram,
					v1.MetricTypeInfo,
					v1.MetricTypeStateset:
					problems = append(problems, Problem{
						Anchor:   AnchorAfter,
						Lines:    expr.Value.Pos.Lines(),
						Reporter: c.Reporter(),
						Summary:  "counter based function called on a non-counter",
						Details:  RateCheckDetails,
						Severity: Bug,
						Diagnostics: []diags.Diagnostic{
							{
								Message: fmt.Sprintf(
									"`%s()` requires a counter, histogram, or summary, but `%s` is a %s according to metrics metadata from %s.",
									call.Func.Name, vs.Name, md.Type,
									promText(c.prom.Name(), metadata.URI),
								),
								Pos:         expr.Value.Pos,
								Expr:        expr.Query().Expr,
								FirstColumn: int(call.PosRange.Start) + 1,
								LastColumn:  int(call.PosRange.End),
								Kind:        diags.Issue,
							},
						},
					})
				}
			}

			for _, e := range entries {
				if e.State == discovery.Removed {
					continue
				}
				if e.PathError != nil {
					continue
				}
				if e.Rule.Error.Err != nil {
					continue
				}
				if e.Rule.RecordingRule != nil && e.Rule.RecordingRule.Expr.SyntaxError() == nil && e.Rule.RecordingRule.Record.Value == vs.Name {
					for _, rsrc := range e.Rule.RecordingRule.Expr.Source() {
						if rsrc.Type != source.AggregateSource {
							continue
						}
						if rvs, ok := source.MostOuterOperation[*promParser.VectorSelector](rsrc); ok {
							metadata, err := pending[rvs.Name].Wait()
							if err != nil {
								if errors.Is(err, promapi.ErrUnsupported) {
									continue
								}
								problems = append(problems, problemFromError(err, rule, c.Reporter(), c.prom.Name(), Bug))
								continue
							}
							canReport := true
							severity := Warning
							for _, md := range metadata.Metadata {
								switch md.Type {
								case v1.MetricTypeCounter,
									v1.MetricTypeHistogram:
									severity = Bug
								case v1.MetricTypeGauge,
									v1.MetricTypeGaugeHistogram,
									v1.MetricTypeSummary,
									v1.MetricTypeInfo,
									v1.MetricTypeStateset,
									v1.MetricTypeUnknown:
									canReport = false
								}
							}
							if !canReport {
								continue
							}
							problems = append(problems, Problem{
								Anchor:   AnchorAfter,
								Lines:    expr.Value.Pos.Lines(),
								Reporter: c.Reporter(),
								Summary:  "chained rate call",
								Details: fmt.Sprintf(
									"You can only calculate `%s()` directly from a counter metric. "+
										"Calling `%s()` on `%s()` results will return bogus results because `%s()` will hide information on when each counter resets. "+
										"You must first calculate `%s()` before calling any aggregation function. Always `sum(%s(counter))`, never `%s(sum(counter))`",
									call.Func.Name, call.Func.Name, rsrc.Operation(), rsrc.Operation(),
									call.Func.Name, call.Func.Name, call.Func.Name,
								),
								Severity: severity,
								Diagnostics: []diags.Diagnostic{
									{
										Message: fmt.Sprintf(
											"`%s(%s(counter))` chain detected, `%s` is called here on results of `%s(%s)`.",
											call.Func.Name, rsrc.Operation(), call, rsrc.Operation(), rvs,
										),
										Pos:         expr.Value.Pos,
										Expr:        expr.Query().Expr,
										FirstColumn: int(rsrc.Position.Start) + 1,
										LastColumn:  int(rsrc.Position.End),
										Kind:        diags.Issue,
									},
								},
							})
						}
					}
				}
			}
		})
	}

	return problems
}

func (c RateCheck) checkRangeDuration(
	ctx context.Context,
	expr *parser.PromQLExpr,
	cfg *promapi.ConfigResult,
	call *promParser.Call,
	m *promParser.MatrixSelector,
	vs *promParser.VectorSelector,
) *Problem {
	globalInterval := cfg.Config.Global.ScrapeInterval
	minRequired := globalInterval * time.Duration(c.minIntervals)

	sel := cleanSelector(vs)
	window := globalInterval * 5
	query := fmt.Sprintf("max(count_over_time(%s[%s]))", sel, output.HumanizeDuration(window))

	qr, err := c.prom.Query(ctx, query).Wait()
	if err == nil && len(qr.Series) > 0 && qr.Series[0].Value > 0 {
		samples := qr.Series[0].Value
		actualInterval := time.Duration(math.Round(float64(window)/samples/float64(time.Second))) * time.Second
		if actualInterval <= 0 {
			actualInterval = time.Duration(float64(window) / samples)
		}
		if m.Range >= actualInterval*time.Duration(c.minIntervals) {
			return nil
		}
		return &Problem{
			Anchor:   AnchorAfter,
			Lines:    expr.Value.Pos.Lines(),
			Reporter: c.Reporter(),
			Summary:  "duration too small",
			Details:  RateCheckDetails,
			Severity: Bug,
			Diagnostics: []diags.Diagnostic{
				{
					Message: fmt.Sprintf(
						"Duration `%s` for `%s()` must be at least %dx the sample interval. %s has a global `scrape_interval` of `%s`, and the observed sample interval for `%s` is ~`%s`.",
						output.HumanizeDuration(m.Range),
						call.Func.Name,
						c.minIntervals,
						promText(c.prom.Name(), cfg.URI),
						output.HumanizeDuration(globalInterval),
						sel,
						output.HumanizeDuration(actualInterval),
					),
					Pos:         expr.Value.Pos,
					Expr:        expr.Query().Expr,
					FirstColumn: int(call.PosRange.Start) + 1,
					LastColumn:  int(call.PosRange.End),
					Kind:        diags.Issue,
				},
			},
		}
	}

	return &Problem{
		Anchor:   AnchorAfter,
		Lines:    expr.Value.Pos.Lines(),
		Reporter: c.Reporter(),
		Summary:  "duration too small",
		Details:  RateCheckDetails,
		Severity: Warning,
		Diagnostics: []diags.Diagnostic{
			{
				Message: fmt.Sprintf(
					"Duration `%s` for `%s()` is less than %dx the global `scrape_interval` (`%s`, minimum `%s`) on %s. Pint cannot measure the actual sample interval for `%s`.",
					output.HumanizeDuration(m.Range),
					call.Func.Name,
					c.minIntervals,
					output.HumanizeDuration(globalInterval),
					output.HumanizeDuration(minRequired),
					promText(c.prom.Name(), cfg.URI),
					sel,
				),
				Pos:         expr.Value.Pos,
				Expr:        expr.Query().Expr,
				FirstColumn: int(call.PosRange.Start) + 1,
				LastColumn:  int(call.PosRange.End),
				Kind:        diags.Issue,
			},
		},
	}
}

func cleanSelector(vs *promParser.VectorSelector) string {
	s := *vs
	s.Offset = 0
	s.OriginalOffset = 0
	s.Timestamp = nil
	s.StartOrEnd = 0
	return s.String()
}

func findRateCall(s *source.Source) (*promParser.Call, bool) {
	for _, op := range s.Operations {
		call, ok := op.Node.(*promParser.Call)
		if !ok {
			continue
		}
		switch call.Func.Name {
		case "rate", "irate", "increase", "deriv":
			return call, true
		}
	}
	return nil, false
}
