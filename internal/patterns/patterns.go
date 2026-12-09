package patterns

import (
	"encoding/json/jsontext"
	"regexp"
	"regexp/syntax"
)

// CompileAnchored compiles s anchored to match the full string.
func CompileAnchored(s string) (*regexp.Regexp, error) {
	if _, err := syntax.Parse(s, syntax.Perl); err != nil {
		return nil, err
	}
	return regexp.Compile("^(?:" + s + ")$")
}

// AnchoredRegexp matches the full string against a user-supplied regexp while
// preserving the original pattern for logs and error messages.
type AnchoredRegexp struct {
	re  *regexp.Regexp
	raw string
}

func NewAnchored(s string) (AnchoredRegexp, error) {
	re, err := CompileAnchored(s)
	if err != nil {
		return AnchoredRegexp{}, err
	}
	return AnchoredRegexp{re: re, raw: s}, nil
}

// NewLiteral returns an AnchoredRegexp that matches s literally while
// preserving s as its string representation.
func NewLiteral(s string) AnchoredRegexp {
	re, _ := CompileAnchored(regexp.QuoteMeta(s))
	return AnchoredRegexp{re: re, raw: s}
}

func (a AnchoredRegexp) MatchString(s string) bool {
	return a.re.MatchString(s)
}

func (a AnchoredRegexp) SubexpNames() []string {
	return a.re.SubexpNames()
}

func (a AnchoredRegexp) FindStringSubmatch(s string) []string {
	return a.re.FindStringSubmatch(s)
}

func (a AnchoredRegexp) String() string {
	return a.raw
}

func (a AnchoredRegexp) MarshalJSONTo(enc *jsontext.Encoder) error {
	return enc.WriteToken(jsontext.String(a.raw))
}
