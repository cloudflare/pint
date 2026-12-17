package source

import (
	"fmt"
	"strconv"
	"strings"

	promParser "github.com/prometheus/prometheus/promql/parser"
)

const (
	durationExprFeature     = "Duration expression"
	unquotedUTF8Names       = "Unquoted UTF-8 name"
	RuleMetadataFeature     = "Recording rule metadata"
	RuleMetadataHelpFeature = "Recording rule `help` metadata"
)

type PrometheusVersion struct {
	Major int
	Minor int
	Patch int
}

func (v PrometheusVersion) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

func (v PrometheusVersion) IsZero() bool {
	return v.Major == 0 && v.Minor == 0 && v.Patch == 0
}

func (v PrometheusVersion) IsLessThan(other PrometheusVersion) bool {
	if v.Major != other.Major {
		return v.Major < other.Major
	}
	if v.Minor != other.Minor {
		return v.Minor < other.Minor
	}
	return v.Patch < other.Patch
}

// ParseVersion parses a Prometheus version string like "2.49.0" or "3.5.0-rc.1"
// into a PrometheusVersion.
func ParseVersion(s string) (PrometheusVersion, error) {
	raw := s
	// Strip leading "v" if present (e.g. "v2.49.0").
	s = strings.TrimPrefix(s, "v")
	// Strip any pre-release suffix (e.g. "3.5.0-rc.1" -> "3.5.0").
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.SplitN(s, ".", 3)
	if len(parts) != 3 {
		return PrometheusVersion{Major: 0, Minor: 0, Patch: 0},
			fmt.Errorf("failed to parse Prometheus version %q: expected major.minor.patch format", raw)
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return PrometheusVersion{Major: 0, Minor: 0, Patch: 0},
			fmt.Errorf("failed to parse Prometheus version %q: %w", raw, err)
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return PrometheusVersion{Major: 0, Minor: 0, Patch: 0},
			fmt.Errorf("failed to parse Prometheus version %q: %w", raw, err)
	}
	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return PrometheusVersion{Major: 0, Minor: 0, Patch: 0},
			fmt.Errorf("failed to parse Prometheus version %q: %w", raw, err)
	}
	return PrometheusVersion{
		Major: major,
		Minor: minor,
		Patch: patch,
	}, nil
}

type FeatureVersion struct {
	Flags         []string
	MinVersion    PrometheusVersion
	StableVersion PrometheusVersion
	IsFatal       bool
}

func ver(major, minor, patch int) PrometheusVersion {
	return PrometheusVersion{Major: major, Minor: minor, Patch: patch}
}

// Features is a registry of PromQL features that require feature flags.
// It maps feature element names to their version and flag requirements.
// Use the package-level default via LookupFeatureVersion, or create a
// custom registry in tests via NewFeatures and SetFeatures.
type Features struct {
	entries map[string]FeatureVersion
}

// NewFeatures creates an empty feature registry.
func NewFeatures() *Features {
	return &Features{entries: map[string]FeatureVersion{}}
}

// Register adds a feature to the registry.
func (f *Features) Register(name string, fv FeatureVersion) {
	f.entries[name] = fv
}

// Lookup returns the FeatureVersion for a given feature element name, if registered.
func (f *Features) Lookup(name string) (FeatureVersion, bool) {
	v, ok := f.entries[name]
	return v, ok
}

// defaultFeatures is the package-level feature registry used by
// LookupFeatureVersion and requireFeature. Tests can replace it
// via SetFeatures.
var defaultFeatures = newDefaultFeatures()

// newDefaultFeatures builds the standard feature registry with all
// known experimental PromQL features.
func newDefaultFeatures() *Features {
	f := NewFeatures()

	// Experimental functions behind promql-experimental-functions.
	f.Register("mad_over_time", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(2, 49, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("sort_by_label", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(2, 49, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("sort_by_label_desc", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(2, 49, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("info", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(2, 55, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("double_exponential_smoothing", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 0, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("ts_of_max_over_time", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 5, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("ts_of_min_over_time", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 5, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("ts_of_last_over_time", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 5, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("first_over_time", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 7, 0),
		StableVersion: ver(3, 14, 0),
		IsFatal:       true,
	})
	f.Register("ts_of_first_over_time", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 7, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("start_timestamp", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 14, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("histogram_quantiles", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 11, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("start", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 12, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("end", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 12, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("range", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 12, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("step", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 12, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})

	f.Register("min_of", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 13, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("max_of", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 13, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register("integral", FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(3, 16, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})

	// Experimental aggregation operators behind promql-experimental-functions.
	f.Register(promParser.ItemTypeStr[promParser.LIMITK], FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(2, 54, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})
	f.Register(promParser.ItemTypeStr[promParser.LIMIT_RATIO], FeatureVersion{
		Flags:         []string{FeatureExperimentalFunctions},
		MinVersion:    ver(2, 54, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})

	// Duration expressions behind promql-duration-expr.
	f.Register(durationExprFeature, FeatureVersion{
		Flags:         []string{FeatureDurationExpr},
		MinVersion:    ver(3, 4, 0),
		StableVersion: ver(3, 14, 0),
		IsFatal:       true,
	})

	// Extended range selectors behind promql-extended-range-selectors.
	// Stable and always-on since Prometheus 3.16.0.
	f.Register(promParser.ItemTypeStr[promParser.ANCHORED], FeatureVersion{
		Flags:         []string{FeatureExtendedRangeSelectors},
		MinVersion:    ver(3, 7, 0),
		StableVersion: ver(3, 16, 0),
		IsFatal:       true,
	})
	f.Register(promParser.ItemTypeStr[promParser.SMOOTHED], FeatureVersion{
		Flags:         []string{FeatureExtendedRangeSelectors},
		MinVersion:    ver(3, 7, 0),
		StableVersion: ver(3, 16, 0),
		IsFatal:       true,
	})

	// Fill modifiers behind promql-binop-fill-modifiers.
	f.Register(promParser.ItemTypeStr[promParser.FILL], FeatureVersion{
		Flags:         []string{FeatureBinopFillModifiers},
		MinVersion:    ver(3, 10, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       true,
	})

	// Unquoted UTF-8 names behind promql-unquoted-utf8-names.
	f.Register(unquotedUTF8Names, FeatureVersion{
		Flags:         []string{FeatureUnquotedUTF8Names},
		MinVersion:    ver(3, 16, 0),
		StableVersion: ver(3, 17, 0),
		IsFatal:       true,
	})

	// Recording rule metadata behind metadata-wal-records / type-and-unit-labels.
	f.Register(RuleMetadataFeature, FeatureVersion{
		Flags:         []string{FeatureMetadataWALRecords, FeatureTypeAndUnitLabels},
		MinVersion:    ver(3, 17, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       false,
	})
	f.Register(RuleMetadataHelpFeature, FeatureVersion{
		Flags:         []string{FeatureMetadataWALRecords},
		MinVersion:    ver(3, 17, 0),
		StableVersion: ver(0, 0, 0),
		IsFatal:       false,
	})

	return f
}

// SetFeatures replaces the package-level feature registry.
// Intended for use in tests to inject fake features.
func SetFeatures(f *Features) {
	defaultFeatures = f
}

// ResetFeatures restores the package-level feature registry to the
// built-in defaults. Call this in test cleanup.
func ResetFeatures() {
	defaultFeatures = newDefaultFeatures()
}

// LookupFeatureVersion returns the FeatureVersion for a given feature
// element name from the default registry, if it exists.
func LookupFeatureVersion(name string) (FeatureVersion, bool) {
	return defaultFeatures.Lookup(name)
}
