package options

import (
	"errors"

	"github.com/cloudflare/pint/internal/checks"
)

type CallSettings struct {
	keyRe     *checks.TemplatedRegexp
	Key       string             `hcl:",label" json:"key"`
	Selectors []SelectorSettings `hcl:"selector,block" json:"selector,omitempty"`
}

func (cs *CallSettings) Validate() (err error) {
	if cs.Key == "" {
		return errors.New("call key cannot be empty")
	}

	if cs.keyRe, err = checks.NewTemplatedRegexp(cs.Key); err != nil {
		return err
	}

	if len(cs.Selectors) == 0 {
		return errors.New("you must specific at least one `selector` block")
	}

	for i := range cs.Selectors {
		if err = cs.Selectors[i].Validate(); err != nil {
			return err
		}
	}

	return nil
}

func (cs CallSettings) KeyRegexp() *checks.TemplatedRegexp {
	return cs.keyRe
}
