package config

import (
	"github.com/cloudflare/pint/internal/checks"
)

type RejectSettings struct {
	re       *checks.TemplatedRegexp
	Regex    string `hcl:",label" json:"key,omitempty"`
	Comment  string `hcl:"comment,optional" json:"comment,omitempty"`
	Severity string `hcl:"severity,optional" json:"severity,omitempty"`

	LabelKeys        bool `hcl:"label_keys,optional" json:"label_keys,omitzero"`
	LabelValues      bool `hcl:"label_values,optional" json:"label_values,omitzero"`
	AnnotationKeys   bool `hcl:"annotation_keys,optional" json:"annotation_keys,omitzero"`
	AnnotationValues bool `hcl:"annotation_values,optional" json:"annotation_values,omitzero"`
}

func (rs *RejectSettings) validate() (err error) {
	if rs.re, err = checks.NewTemplatedRegexp(rs.Regex); err != nil {
		return err
	}

	if rs.Severity != "" {
		if _, err = checks.ParseSeverity(rs.Severity); err != nil {
			return err
		}
	}

	return nil
}

func (rs RejectSettings) getSeverity(fallback checks.Severity) checks.Severity {
	if rs.Severity != "" {
		sev, _ := checks.ParseSeverity(rs.Severity)
		return sev
	}
	return fallback
}
