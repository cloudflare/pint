---
layout: default
parent: Checks
grand_parent: Documentation
---

# promql/rate

This check inspects `rate()`, `irate()`, `increase()` and `deriv()` function calls used in queries
to verify that:

- [Range queries](https://prometheus.io/docs/prometheus/latest/querying/basics/#range-vector-selectors)
  use a valid time range.
  Prometheus needs at least two samples to calculate a rate, so the time range must be at least 2x the scrape interval.
  First, pint reads the global `scrape_interval` from each selected Prometheus server and compares the time range to it.
  Scrape jobs and recording rule groups can override the global `scrape_interval`.
  If a time range is less than 2x the global `scrape_interval`, pint queries Prometheus to measure the actual sample interval for matching series:
  - If the time range is less than 2x the observed sample interval, pint reports a bug.
  - If the observed sample interval fits at least two samples in the time range, pint reports no problem.
  - If pint cannot measure the actual sample interval (for example, no matching series exist or the query fails), pint reports a warning based on the global `scrape_interval`.
- Metrics passed to `rate()`, `irate()`, and `increase()` are counters, histograms, or summaries (not gauges, gauge histograms, info, or stateset metrics).
  These functions interpret any value decrease as a counter reset, which produces wrong values for non-cumulative metric types.
  For gauges, use [`delta()`](https://prometheus.io/docs/prometheus/latest/querying/functions/#delta) or [`deriv()`](https://prometheus.io/docs/prometheus/latest/querying/functions/#deriv) instead.
- `rate()`, `irate()`, and `increase()` do not run on the result of an aggregation such as `sum(counter)` or `sum(histogram)`.
  Aggregating before calculating a rate hides counter resets and produces wrong results.
  Pint detects these chains through recording rules.
  See [this blog post](https://www.robustperception.io/rate-then-sum-never-sum-then-rate/) for details.

## Common problems

### Metadata mismatch

Metric type checks are using
[metadata API](https://prometheus.io/docs/prometheus/latest/querying/api/#querying-metric-metadata).
Metadata is aggregated from all scraped metrics.

This can cause a few potential problems:

- You might have the same metric reported with multiple different types and Prometheus or pint won't know
  which time series is which type, because all we have to match a metric to a type is its name.
  Best solution here is to never export same name as multiple metrics with different types.
- If you change the type of some exported metric then the old type will still show up in metadata,
  plus the new one, as long as there's at least one target still exporting old metric type.
  If you accidentally exported some metric with wrong type, then fixed it, but pint is still complaining,
  then it's very likely that you didn't release your fix to all targets yet.

## Configuration

This check doesn't have any configuration options.

## How to enable it

This check is enabled by default for all configured Prometheus servers.

Example:

```js
prometheus "prod" {
  uri     = "https://prometheus-prod.example.com"
  timeout = "60s"
  include = [
    "rules/prod/.*",
    "rules/common/.*",
  ]
}

prometheus "dev" {
  uri     = "https://prometheus-dev.example.com"
  timeout = "30s"
  include = [
    "rules/dev/.*",
    "rules/common/.*",
  ]
}
```

## How to disable it

You can disable this check globally by adding this config block:

```js
checks {
  disabled = ["promql/rate"]
}
```

You can also disable it for all rules inside a given file by adding
a comment anywhere in that file. Example:

```yaml
# pint file/disable promql/rate
```

Or you can disable it per rule by adding a comment to it. Example:

```yaml
# pint disable promql/rate
```

If you want to disable only individual instances of this check
you can add a more specific comment.

```yaml
# pint disable promql/rate($prometheus)
```

Where `$prometheus` is the name of Prometheus server to disable.

Example:

```yaml
# pint disable promql/rate(prod)
```

## How to snooze it

You can disable this check until a given time by adding a comment to it. Example:

```yaml
# pint snooze $TIMESTAMP promql/rate
```

Where `$TIMESTAMP` is either [RFC3339](https://www.rfc-editor.org/rfc/rfc3339)
formatted or `YYYY-MM-DD`.
Adding this comment will disable `promql/rate` *until* `$TIMESTAMP`, after which
the check will be re-enabled.
