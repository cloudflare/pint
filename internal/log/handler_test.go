package log

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHandler(t *testing.T) {
	type testCaseT struct {
		run      func(l *slog.Logger)
		format   Format
		expected string
		noColor  bool
	}

	testCases := []testCaseT{
		{
			noColor: true,
			run: func(l *slog.Logger) {
				l.Debug("foo", slog.Int("count", 5))
			},
			expected: "level=DEBUG msg=foo count=5\n",
		},
		{
			noColor: false,
			run: func(l *slog.Logger) {
				l.Debug("foo", slog.Int("count", 5))
			},
			expected: "[2mlevel=[0m[95mDEBUG[0m [2mmsg=[0m[97mfoo[0m [2mcount=[0m[94m5[0m\n", // nolint: staticcheck
		},
		{
			noColor: true,
			run: func(l *slog.Logger) {
				l.Debug("foo", slog.Int("count", 5))
				l.Info("bar", slog.String("string", "a b c"), slog.Any("list", []int{1, 2, 3}))
			},
			expected: "level=DEBUG msg=foo count=5\nlevel=INFO msg=bar string=\"a b c\" list=[1,2,3]\n",
		},
		{
			noColor: true,
			run: func(l *slog.Logger) {
				l.Warn("bar", slog.Any("strings", []string{"a", "b", "c + d"}))
			},
			expected: "level=WARN msg=bar strings=[\"a\",\"b\",\"c + d\"]\n",
		},
		{
			noColor: true,
			run: func(l *slog.Logger) {
				l.Error("bar", slog.Any("err", errors.New("error")))
			},
			expected: "level=ERROR msg=bar err=error\n",
		},
		{
			noColor: false,
			run: func(l *slog.Logger) {
				l.Error("bar", slog.Any("err", errors.New("error")))
			},
			expected: "[2mlevel=[0m[91mERROR[0m [2mmsg=[0m[97mbar[0m [2merr=[0m[91merror[0m\n", // nolint: staticcheck
		},
		{
			noColor: true,
			run: func(l *slog.Logger) {
				l.Error("bar", slog.Any("err", nil))
			},
			expected: "level=ERROR msg=bar err=null\n",
		},
		{
			noColor: true,
			run: func(l *slog.Logger) {
				l.Error("bar", slog.Any("err", math.Inf(1)))
			},
			expected: "level=ERROR msg=bar err=+Inf\n",
		},
		{
			noColor: true,
			run: func(l *slog.Logger) {
				l.With(slog.String("with", "true")).Error("bar")
			},
			expected: "level=ERROR msg=bar\n",
		},
		{
			noColor: true,
			run: func(l *slog.Logger) {
				l.Info("bar", slog.Group("group", slog.String("with", "true")))
			},
			expected: "level=INFO msg=bar group=[with=true]\n",
		},
		{
			noColor: true,
			run: func(l *slog.Logger) {
				l.WithGroup("group").Info("bar", slog.String("with", "true"))
			},
			expected: "level=INFO msg=bar with=true\n",
		},
		{
			noColor: true,
			run: func(l *slog.Logger) {
				h := l.Handler()
				r := slog.NewRecord(time.Now(), slog.LevelInfo, "bar", 0)
				_ = h.Handle(context.Background(), r)
			},
			expected: "level=INFO msg=bar\n",
		},
		{
			noColor: true,
			run: func(l *slog.Logger) {
				h := l.Handler()
				r := slog.NewRecord(time.Now(), slog.LevelError, "bar", 0)
				r.AddAttrs(slog.Any("err", errors.New("error")))
				_ = h.Handle(context.Background(), r)
			},
			expected: "level=ERROR msg=bar err=error\n",
		},
		{
			format: FormatJSON,
			run: func(l *slog.Logger) {
				l.Debug("foo", slog.Int("count", 5))
			},
			expected: "{\"level\":\"DEBUG\",\"msg\":\"foo\",\"count\":5}\n",
		},
		{
			format: FormatJSON,
			run: func(l *slog.Logger) {
				l.Info("bar", slog.String("string", "a b c"), slog.Any("list", []int{1, 2, 3}))
			},
			expected: "{\"level\":\"INFO\",\"msg\":\"bar\",\"string\":\"a b c\",\"list\":[1,2,3]}\n",
		},
		{
			format: FormatJSON,
			run: func(l *slog.Logger) {
				l.Error("bar", slog.Any("err", errors.New("error")))
			},
			expected: "{\"level\":\"ERROR\",\"msg\":\"bar\",\"err\":\"error\"}\n",
		},
		{
			format: FormatJSON,
			run: func(l *slog.Logger) {
				l.Info("bar", slog.Group("group", slog.String("time", "keep")))
			},
			expected: "{\"level\":\"INFO\",\"msg\":\"bar\",\"group\":{\"time\":\"keep\"}}\n",
		},
	}

	for i, tc := range testCases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			format := tc.format
			if format == "" {
				format = FormatText
			}
			dst := bytes.NewBufferString("")
			tc.run(slog.New(newHandler(dst, slog.LevelDebug.Level(), format, tc.noColor)))
			require.Equal(t, tc.expected, dst.String())
		})
	}
}

type failWriter struct{}

func (w failWriter) Write(_ []byte) (int, error) {
	return 0, errors.New("write error")
}

// Verify that Handle returns an error when the underlying writer fails.
func TestHandlerWriteError(t *testing.T) {
	h := newHandler(failWriter{}, slog.LevelDebug.Level(), FormatText, true)
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "bar", 0)
	err := h.Handle(context.Background(), r)
	require.EqualError(t, err, "failed to write buffer: write error")
}
