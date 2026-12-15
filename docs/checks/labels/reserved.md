---
layout: default
parent: Checks
grand_parent: Documentation
---

# labels/reserved

This check looks for reserved labels set in rule and group `labels`.

Prometheus removes the `__type__` and `__unit__` labels from alert labels
and from `ALERTS` and `ALERTS_FOR_STATE` series.
Recording rules overwrite them with metric metadata,
so setting them in `labels` has no effect.

Label names starting with `__` are reserved for internal use by Prometheus.
Setting any other `__` label breaks this convention and can conflict with labels
managed by Prometheus.

## Configuration

This check doesn't have any configuration options.

## How to enable it

This check is enabled by default for all rules.

## How to disable it

You can disable this check globally by adding this config block:

```js
checks {
  disabled = ["labels/reserved"]
}
```

You can also disable it for all rules inside a given file by adding
a comment anywhere in that file. Example:

```yaml
# pint file/disable labels/reserved
```

Or you can disable it per rule by adding a comment to it. Example:

```yaml
# pint disable labels/reserved
```

## How to snooze it

You can disable this check until a given time by adding a comment to it. Example:

```yaml
# pint snooze $TIMESTAMP labels/reserved
```

Where `$TIMESTAMP` is either [RFC3339](https://www.rfc-editor.org/rfc/rfc3339)
formatted or `YYYY-MM-DD`.
Adding this comment will disable `labels/reserved` *until* `$TIMESTAMP`, after which
the check will be re-enabled.
