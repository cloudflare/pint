package config

import (
	"regexp"

	"github.com/cloudflare/pint/internal/patterns"
)

type Owners struct {
	Allowed []string `hcl:"allowed,optional" json:"allowed,omitempty"`

	allowedRe []*regexp.Regexp
}

func (o *Owners) validate() error {
	o.allowedRe = nil
	for _, pattern := range o.Allowed {
		re, err := patterns.CompileAnchored(pattern)
		if err != nil {
			return err
		}
		o.allowedRe = append(o.allowedRe, re)
	}
	return nil
}

func (o Owners) CompileAllowed() []*regexp.Regexp {
	if len(o.allowedRe) == 0 {
		return []*regexp.Regexp{regexp.MustCompile(".*")}
	}
	return o.allowedRe
}
