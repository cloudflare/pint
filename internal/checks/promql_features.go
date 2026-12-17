package checks

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	promParser "github.com/prometheus/prometheus/promql/parser"

	"github.com/cloudflare/pint/internal/diags"
	"github.com/cloudflare/pint/internal/discovery"
	"github.com/cloudflare/pint/internal/parser"
	"github.com/cloudflare/pint/internal/parser/source"
	"github.com/cloudflare/pint/internal/promapi"
)

const (
	FeaturesCheckName           = "promql/features"
	FeaturesCheckDetails        = "See the [Prometheus feature flags documentation](https://prometheus.io/docs/prometheus/latest/feature_flags/) for details on enabling experimental features."
	FeaturesCheckVersionDetails = "This feature is not available in the running Prometheus version."
)

func NewFeaturesCheck(prom *promapi.FailoverGroup) FeaturesCheck {
	return FeaturesCheck{
		prom:     prom,
		instance: fmt.Sprintf("%s(%s)", FeaturesCheckName, prom.Name()),
	}
}

type FeaturesCheck struct {
	prom     *promapi.FailoverGroup
	instance string
}

func (c FeaturesCheck) Meta() CheckMeta {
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

func (c FeaturesCheck) String() string {
	return c.instance
}

func (c FeaturesCheck) Reporter() string {
	return FeaturesCheckName
}

func (c FeaturesCheck) Check(ctx context.Context, entry *discovery.Entry, _ []*discovery.Entry) (problems []Problem) {
	expr := entry.Rule.Expr()
	if expr.SyntaxError() != nil {
		return problems
	}

	needed := requiredFeatures(entry.Rule)
	if len(needed) == 0 {
		return problems
	}

	flags, err := c.prom.Flags(ctx).Wait()
	if err != nil {
		if errors.Is(err, promapi.ErrUnsupported) {
			c.prom.DisableCheck(promapi.APIPathFlags, c.Reporter())
			return problems
		}
		problems = append(problems, problemFromError(err, entry.Rule, c.Reporter(), c.prom.Name(), Warning))
		return problems
	}

	var serverVersion source.PrometheusVersion
	bi, err := c.prom.BuildInfo(ctx).Wait()
	if err != nil {
		if errors.Is(err, promapi.ErrUnsupported) {
			c.prom.DisableCheck(promapi.APIPathBuildInfo, c.Reporter())
		}
	} else {
		serverVersion, err = source.ParseVersion(bi.Version)
		if err != nil {
			problems = append(problems, problemFromError(err, entry.Rule, c.Reporter(), c.prom.Name(), Warning))
			return problems
		}
	}

	enabled := enabledFeatures(flags.Flags)
	for _, req := range needed {
		fv, _ := source.LookupFeatureVersion(req.name)

		versionTooOld := !serverVersion.IsZero() && serverVersion.IsLessThan(fv.MinVersion)
		graduated := !serverVersion.IsZero() && !fv.StableVersion.IsZero() && !serverVersion.IsLessThan(fv.StableVersion)

		if graduated {
			continue
		}

		if !versionTooOld && slices.ContainsFunc(fv.Flags, func(f string) bool { return enabled[f] }) {
			continue
		}

		severity := Bug
		if !versionTooOld && !fv.IsFatal {
			severity = Warning
		}

		summary := "required feature flag not enabled"
		details := FeaturesCheckDetails
		if versionTooOld {
			summary = "feature not supported by Prometheus version"
			details = FeaturesCheckVersionDetails
		}

		msg := featureMessage(req.formatName(), fv, c.prom.Name(), flags.URI, serverVersion)
		for i := range req.diags {
			req.diags[i].Message = msg
		}
		problems = append(problems, Problem{
			Anchor:      AnchorAfter,
			Lines:       req.lines,
			Reporter:    c.Reporter(),
			Summary:     summary,
			Details:     details,
			Severity:    severity,
			Diagnostics: req.diags,
		})
	}

	return problems
}

type requiredFeature struct {
	name  string
	diags []diags.Diagnostic
	lines diags.LineRange
}

func (req requiredFeature) formatName() string {
	if _, ok := promParser.Functions[req.name]; ok {
		return fmt.Sprintf("`%s`", req.name)
	}
	for _, s := range promParser.ItemTypeStr {
		if s == req.name {
			return fmt.Sprintf("`%s`", req.name)
		}
	}
	return req.name
}

func requiredFeatures(rule parser.Rule) []requiredFeature {
	expr := rule.Expr()
	seen := map[string]*requiredFeature{}
	add := func(name string, lines diags.LineRange, d diags.Diagnostic) {
		if existing, ok := seen[name]; ok {
			existing.diags = append(existing.diags, d)
			existing.lines.First = min(existing.lines.First, lines.First)
			existing.lines.Last = max(existing.lines.Last, lines.Last)
			return
		}
		seen[name] = &requiredFeature{
			name:  name,
			lines: lines,
			diags: []diags.Diagnostic{d},
		}
	}

	for _, src := range expr.Source() {
		src.WalkSources(func(s *source.Source, _ *source.Join, _ *source.Unless) {
			for _, req := range s.NeedsFeatures {
				for _, frag := range req.Fragments {
					add(req.Name, expr.Value.Pos.Lines(), diags.Diagnostic{
						Message:     "",
						Pos:         expr.Value.Pos,
						Expr:        expr.Query().Expr,
						FirstColumn: int(frag.Start) + 1,
						LastColumn:  int(frag.End),
						Kind:        diags.Issue,
					})
				}
			}
		})
	}

	for _, rf := range rule.NeedsFeatures {
		add(rf.Name, rf.Pos.Lines(), diags.Diagnostic{
			Message:     "",
			Pos:         rf.Pos,
			Expr:        nil,
			FirstColumn: 1,
			LastColumn:  rf.Pos.Len(),
			Kind:        diags.Issue,
		})
	}

	features := make([]requiredFeature, 0, len(seen))
	for _, req := range seen {
		features = append(features, *req)
	}
	slices.SortFunc(features, func(a, b requiredFeature) int {
		afv, _ := source.LookupFeatureVersion(a.name)
		bfv, _ := source.LookupFeatureVersion(b.name)
		if c := cmp.Compare(afv.Flags[0], bfv.Flags[0]); c != 0 {
			return c
		}
		return cmp.Compare(a.name, b.name)
	})
	return features
}

func featureMessage(featureName string, fv source.FeatureVersion, name, uri string, sv source.PrometheusVersion) string {
	if !sv.IsZero() && sv.IsLessThan(fv.MinVersion) {
		return fmt.Sprintf(
			"%s requires Prometheus %s or later but %s is running %s.",
			featureName, fv.MinVersion, promText(name, uri), sv,
		)
	}
	flags := make([]string, len(fv.Flags))
	for i, f := range fv.Flags {
		flags[i] = fmt.Sprintf("`--enable-feature=%s`", f)
	}
	flagList := strings.Join(flags, " or ")
	if sv.IsZero() {
		return fmt.Sprintf(
			"%s was added in Prometheus %s and requires %s to be set on %s.",
			featureName, fv.MinVersion,
			flagList, promText(name, uri),
		)
	}
	return fmt.Sprintf(
		"%s requires %s to be set on %s.",
		featureName,
		flagList, promText(name, uri),
	)
}

func enabledFeatures(flags map[string]string) map[string]bool {
	enabled := map[string]bool{}
	if raw, ok := flags["enable-feature"]; ok {
		for f := range strings.SplitSeq(raw, ",") {
			enabled[strings.TrimSpace(f)] = true
		}
	}
	return enabled
}
