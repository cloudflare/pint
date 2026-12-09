package config_test

import (
	"context"
	"log/slog"
	"strconv"
	"testing"

	"github.com/neilotoole/slogt/v2"

	"github.com/cloudflare/pint/internal/config"
	"github.com/cloudflare/pint/internal/discovery"
	"github.com/cloudflare/pint/internal/parser"

	"github.com/stretchr/testify/require"
)

func TestMatch(t *testing.T) {
	type testCaseT struct {
		entry   *discovery.Entry
		cmd     config.ContextCommandVal
		path    string
		match   config.Match
		isMatch bool
	}

	testCases := []testCaseT{
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match:   config.Match{},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Path: "bar.yaml",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Path: "foo.yaml",
			},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Path: ".+.yaml",
			},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Path: "bar.+.yaml",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Alert: parser.YamlNode{Value: "Foo"},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Name: "Foo",
			},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Alert: parser.YamlNode{Value: "Foo"},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Name: "Foo",
				Path: "bar.yml",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Alert: parser.YamlNode{Value: "Foo"},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Name: "Bar",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					RecordingRule: &parser.RecordingRule{
						Record: parser.YamlNode{Value: "Foo"},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Name: "Bar",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					RecordingRule: &parser.RecordingRule{
						Labels: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "cluster"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Label: &config.MatchLabel{Key: "foo", Value: "bar"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					RecordingRule: &parser.RecordingRule{
						Labels: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "cluster"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Annotation: &config.MatchAnnotation{Key: "foo", Value: "bar"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					RecordingRule: &parser.RecordingRule{
						Labels: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "cluster"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Annotation: &config.MatchAnnotation{Key: "cluster", Value: "dev"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					RecordingRule: &parser.RecordingRule{
						Labels: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "cluster"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Label: &config.MatchLabel{Key: "cluster", Value: "dev"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					RecordingRule: &parser.RecordingRule{
						Labels: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "cluster"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Annotation: &config.MatchAnnotation{Key: "cluster", Value: "prod"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					RecordingRule: &parser.RecordingRule{
						Labels: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "cluster"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Label: &config.MatchLabel{Key: "cluster", Value: "prod"},
			},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Kind: "alerting",
			},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{},
				},
				State: discovery.Noop,
			},
			match:   config.Match{},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Kind: "recording",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					RecordingRule: &parser.RecordingRule{},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Kind: "recording",
			},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					RecordingRule: &parser.RecordingRule{},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Kind: "alerting",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Annotations: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "cluster"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Label: &config.MatchLabel{Key: "foo", Value: "bar"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Annotations: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "cluster"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Annotation: &config.MatchAnnotation{Key: "foo", Value: "bar"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Annotations: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "cluster"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Label: &config.MatchLabel{Key: "cluster", Value: "prod"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Annotations: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "cluster"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Annotation: &config.MatchAnnotation{Key: "cluster", Value: "prod"},
			},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Annotation: &config.MatchAnnotation{Key: "cluster", Value: "prod"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Label: &config.MatchLabel{Key: "cluster", Value: "prod"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Command: &config.LintCommand,
			},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Command: &config.WatchCommand,
			},
			isMatch: false,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Command: &config.CICommand,
				Path:    "bar.yaml",
			},
			isMatch: false,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Command: &config.CICommand,
				State:   config.CIStates,
			},
			isMatch: false,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Added,
			},
			match: config.Match{
				Command: &config.CICommand,
			},
			isMatch: true,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Command: &config.CICommand,
				State:   []string{config.StateAny},
			},
			isMatch: true,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Command: &config.CICommand,
				State:   []string{config.StateAdded},
			},
			isMatch: false,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Command: &config.CICommand,
				State:   []string{config.StateUnmodified},
			},
			isMatch: true,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Moved,
			},
			match: config.Match{
				Command: &config.CICommand,
				State:   []string{config.StateUnmodified},
			},
			isMatch: false,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Modified,
			},
			match: config.Match{
				Command: &config.CICommand,
				State:   []string{config.StateModified},
			},
			isMatch: true,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Removed,
			},
			match: config.Match{
				State: []string{config.StateModified},
			},
			isMatch: false,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Moved,
			},
			match: config.Match{
				State: []string{config.StateRenamed},
			},
			isMatch: true,
		},
		{
			cmd:  config.CICommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Unknown,
			},
			match: config.Match{
				State: []string{config.StateRenamed},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match:   config.Match{},
			isMatch: true,
		},
		{
			cmd:  config.WatchCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match:   config.Match{},
			isMatch: true,
		},
		{
			cmd:  config.WatchCommand,
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				State: []string{},
			},
			isMatch: true,
		},
		{
			path: "foo.yaml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match:   config.Match{},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Path: "foo.yml|bar.yml",
			},
			isMatch: true,
		},
		{
			cmd:  config.LintCommand,
			path: "foo.yml.bak",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Path: "foo.yml|bar.yml",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "dir/bar.yml",
			entry: &discovery.Entry{
				Rule:  parser.Rule{},
				State: discovery.Noop,
			},
			match: config.Match{
				Path: "foo.yml|bar.yml",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "rules.yml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Alert: parser.YamlNode{Value: "FooExtra"},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Name: "Foo|Bar",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "rules.yml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Alert: parser.YamlNode{Value: "ExtraBar"},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Name: "Foo|Bar",
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "rules.yml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Labels: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "env_extra"},
									Value: &parser.YamlNode{Value: "prod"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Label: &config.MatchLabel{Key: "env|cluster", Value: "prod"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "rules.yml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Labels: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "env"},
									Value: &parser.YamlNode{Value: "my_staging"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Label: &config.MatchLabel{Key: "env", Value: "prod|staging"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "rules.yml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Annotations: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "summary_extra"},
									Value: &parser.YamlNode{Value: "ok"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Annotation: &config.MatchAnnotation{Key: "summary|description", Value: "ok"},
			},
			isMatch: false,
		},
		{
			cmd:  config.LintCommand,
			path: "rules.yml",
			entry: &discovery.Entry{
				Rule: parser.Rule{
					AlertingRule: &parser.AlertingRule{
						Annotations: &parser.YamlMap{
							Items: []*parser.YamlKeyValue{
								{
									Key:   &parser.YamlNode{Value: "priority"},
									Value: &parser.YamlNode{Value: "not_high"},
								},
							},
						},
					},
				},
				State: discovery.Noop,
			},
			match: config.Match{
				Annotation: &config.MatchAnnotation{Key: "priority", Value: "critical|high"},
			},
			isMatch: false,
		},
	}

	for i := range testCases {
		t.Run(strconv.Itoa(i+1), func(t *testing.T) {
			slog.SetDefault(slogt.New(t))
			require.NoError(t, testCases[i].match.Validate(true))
			ctx := context.WithValue(t.Context(), config.CommandKey, testCases[i].cmd)
			isMatch := testCases[i].match.IsMatch(ctx, testCases[i].path, testCases[i].entry)
			require.Equal(t, testCases[i].isMatch, isMatch)
		})
	}
}
