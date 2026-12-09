package config

import (
	"fmt"

	"github.com/prometheus/common/model"

	"github.com/cloudflare/pint/internal/git"
	"github.com/cloudflare/pint/internal/parser"
	"github.com/cloudflare/pint/internal/patterns"
)

const (
	SchemaPrometheus = "prometheus"
	SchemaThanos     = "thanos"

	NamesLegacy = "legacy"
	NamesUTF8   = "utf-8"
)

type Parser struct {
	Schema  string   `hcl:"schema,optional" json:"schema,omitempty"`
	Names   string   `hcl:"names,optional" json:"names,omitempty"`
	Relaxed []string `hcl:"relaxed,optional" json:"relaxed,omitempty"`
	Include []string `hcl:"include,optional" json:"include,omitempty"`
	Exclude []string `hcl:"exclude,optional" json:"exclude,omitempty"`

	relaxedRe []patterns.AnchoredRegexp
	includeRe []patterns.AnchoredRegexp
	excludeRe []patterns.AnchoredRegexp
	opts      parser.Options
}

func (p Parser) Options() parser.Options {
	return p.opts
}

func (p Parser) PathFilter() git.PathFilter {
	return git.NewPathFilter(p.includeRe, p.excludeRe, p.relaxedRe)
}

func (p *Parser) ExcludePath(path string) {
	p.Exclude = append(p.Exclude, path)
	p.excludeRe = append(p.excludeRe, patterns.NewLiteral(path))
}

func (p Parser) getSchema() string {
	if p.Schema == "" {
		return SchemaPrometheus
	}
	return p.Schema
}

func (p Parser) getNames() string {
	if p.Names == "" {
		return NamesUTF8
	}
	return p.Names
}

func (p *Parser) validate() (err error) {
	switch s := p.getSchema(); s {
	case SchemaPrometheus:
	case SchemaThanos:
	default:
		return fmt.Errorf("unsupported parser schema: %s", s)
	}

	switch n := p.getNames(); n {
	case NamesUTF8:
	case NamesLegacy:
	default:
		return fmt.Errorf("unsupported parser names: %s", n)
	}

	if p.relaxedRe, err = compileAnchoredSlice(p.Relaxed); err != nil {
		return err
	}
	if p.includeRe, err = compileAnchoredSlice(p.Include); err != nil {
		return err
	}
	if p.excludeRe, err = compileAnchoredSlice(p.Exclude); err != nil {
		return err
	}

	return nil
}

func compileAnchoredSlice(raw []string) ([]patterns.AnchoredRegexp, error) {
	var compiled []patterns.AnchoredRegexp
	for _, s := range raw {
		re, err := patterns.NewAnchored(s)
		if err != nil {
			return nil, err
		}
		compiled = append(compiled, re)
	}
	return compiled, nil
}

func (p *Parser) initOptions() {
	var names model.ValidationScheme
	if p.getNames() == NamesLegacy {
		names = model.LegacyValidation
	} else {
		names = model.UTF8Validation
	}

	var schema parser.Schema
	if p.getSchema() == SchemaThanos {
		schema = parser.ThanosSchema
	}

	p.opts = parser.Options{
		Names:    names,
		Schema:   schema,
		IsStrict: false,
	}
}
