---
layout: default
parent: Checks
grand_parent: Documentation
---

# promql/features

This check verifies that PromQL queries don't use features that require
`--enable-feature=...` flags that are not enabled on the Prometheus server
this rule would be deployed to.

Some PromQL features are experimental and must be explicitly enabled on
the Prometheus server. If a rule uses such features but the target Prometheus
server doesn't have the required feature flags enabled, the query will fail
at evaluation time.

Pint will query the [flags API](https://prometheus.io/docs/prometheus/latest/querying/api/#flags)
of each configured Prometheus server to get the list of enabled feature flags
and compare it against features required by the query.
It will also query the [build info API](https://prometheus.io/docs/prometheus/latest/querying/api/#build-information)
to determine the running Prometheus version and report when a feature
requires a newer version than the one running.

Currently detected features:

- `promql-experimental-functions` - required when using experimental PromQL functions
  such as `mad_over_time`, `sort_by_label`, `sort_by_label_desc`, `info`,
  `double_exponential_smoothing`, `min_of`, `max_of`, `integral`, `start`, `end`, `range`, `step`,
  `start_timestamp`, `limitk`, `limit_ratio`, and others.
- `promql-duration-expr` - required when using arithmetic expressions in time durations.
- `promql-extended-range-selectors` - required when using `anchored` or `smoothed` range selector modifiers.
- `promql-binop-fill-modifiers` - required when using `fill()`, `fill_left()`, or `fill_right()` binary operator modifiers.
- `promql-unquoted-utf8-names` - required when using unquoted metric or label names
  with Unicode letters or dots, like `http.server.request.duration{service.name="api"}`.
- `metadata-wal-records` - required when using `metadata` (`help`, `type`, or `unit`) on recording rules.
- `type-and-unit-labels` - required when using `type` or `unit` in recording rule `metadata` without `metadata-wal-records`.

Features that became stable and no longer require a feature flag:

- `first_over_time()` - stable since Prometheus v3.14.0.
- Arithmetic expressions in range selectors (e.g. `[5m+1m]`, `[step() * 4]`) - stable since Prometheus v3.14.0.
- `anchored` and `smoothed` range selector modifiers - stable since Prometheus v3.16.0.
- Unquoted UTF-8 metric and label names - stable since Prometheus v3.17.0.

See [Prometheus feature flags documentation](https://prometheus.io/docs/prometheus/latest/feature_flags/)
for details on each feature.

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
  disabled = ["promql/features"]
}
```

You can also disable it for all rules inside a given file by adding
a comment anywhere in that file. Example:

```yaml
# pint file/disable promql/features
```

Or you can disable it per rule by adding a comment to it. Example:

```yaml
# pint disable promql/features
```

If you want to disable only individual instances of this check
you can add a more specific comment.

```yaml
# pint disable promql/features($prometheus)
```

Where `$prometheus` is the name of Prometheus server to disable.

Example:

```yaml
# pint disable promql/features(prod)
```

## How to snooze it

You can disable this check until a given time by adding a comment to it. Example:

```yaml
# pint snooze $TIMESTAMP promql/features
```

Where `$TIMESTAMP` is either [RFC3339](https://www.rfc-editor.org/rfc/rfc3339)
formatted or `YYYY-MM-DD`.
Adding this comment will disable `promql/features` *until* `$TIMESTAMP`, after which
the check will be re-enabled.
