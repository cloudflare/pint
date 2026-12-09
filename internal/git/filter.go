package git

import (
	"context"
	"log/slog"

	"github.com/cloudflare/pint/internal/patterns"
)

func NewPathFilter(include, exclude, relaxed []patterns.AnchoredRegexp) PathFilter {
	return PathFilter{
		include: include,
		exclude: exclude,
		relaxed: relaxed,
	}
}

type PathFilter struct {
	include []patterns.AnchoredRegexp
	exclude []patterns.AnchoredRegexp
	relaxed []patterns.AnchoredRegexp
}

func (pf PathFilter) IsPathAllowed(path string) (ok bool) {
	if len(pf.include) == 0 && len(pf.exclude) == 0 {
		return true
	}

	for _, pattern := range pf.exclude {
		if pattern.MatchString(path) {
			slog.LogAttrs(
				context.Background(), slog.LevelDebug, "File path is in the exclude list",
				slog.String("path", path),
				slog.Any("exclude", pf.exclude),
			)
			return false
		}
	}

	for _, pattern := range pf.include {
		if pattern.MatchString(path) {
			slog.LogAttrs(
				context.Background(), slog.LevelDebug, "File path is in the include list",
				slog.String("path", path),
				slog.Any("include", pf.include),
			)
			return true
		}
	}

	ok = len(pf.include) == 0
	if !ok {
		slog.LogAttrs(
			context.Background(), slog.LevelDebug, "File path is not allowed",
			slog.String("path", path),
			slog.Any("include", pf.include),
			slog.Any("exclude", pf.exclude),
		)
	}
	return ok
}

func (pf PathFilter) IsRelaxed(path string) bool {
	for _, r := range pf.relaxed {
		if v := r.MatchString(path); v {
			return true
		}
	}
	return false
}
