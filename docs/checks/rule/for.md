---
layout: default
parent: Checks
grand_parent: Documentation
---

# rule/for

This check allows to enforce the presence of `for` or `keep_firing_for` field
on alerting rules.
You can configure it to enforce some minimal and/or maximum duration
set on alerts via `for` and/or `keep_firing_for` fields.

## Configuration

This check uses either `for` or `keep_firing_for` configuration
blocks inside a `rule` block, depending on which alerting rule field you want to enforce.

Syntax:

```js
for {
  comment  = "comment"
  severity = "bug|warning|info"
  min      = "5m"
  max      = "10m"
}
keep_firing_for {
  comment  = "comment"
  severity = "bug|warning|info"
  min      = "5m"
  max      = "10m"
}
```

- `comment` - set a custom comment that will be added to reported problems.
- `severity` - set custom severity for reported issues, defaults to a bug.
- `min` - minimum required `for` or `keep_firing_for` value for matching alerting rules.
  If not set minimum duration won't be enforced.
- `max` - maximum allowed `for` or `keep_firing_for` value for matching alerting rules.
  If not set maximum duration won't be enforced.

At least one of `min` or `max` must be set.

## How to enable it

This check is not enabled by default as it requires explicit configuration
to work.
To enable it add one or more `rule {...}` blocks with `for` and/or `keep_firing_for`
blocks.

Examples:

Enforce that all alerts have `for` fields of `5m` or more:

```js
rule {
  match {
    kind = "alerting"
  }

  for {
    comment  = "All alert rules must have for:5m (or more) to avoid flaky alerts"
    severity = "bug"
    min      = "5m"
  }
}
```

Enforce that all alerts have `keep_firing_for` fields with no more than `1h`:

```js
rule {
  match {
    kind = "alerting"
  }

  keep_firing_for {
    severity = "bug"
    max      = "1h"
  }
}
```

To enforce both at the same time:

```js
rule {
  match {
    kind = "alerting"
  }

  for {
    severity = "bug"
    min      = "5m"
    max      = "10m"
  }

  keep_firing_for {
    severity = "bug"
    max      = "1h"
  }
}
```

## How to disable it

You can disable this check globally by adding this config block:

```js
checks {
  disabled = ["rule/for"]
}
```

You can also disable it for all rules inside a given file by adding
a comment anywhere in that file. Example:

```yaml
# pint file/disable rule/for
```

Or you can disable it per rule by adding a comment to it. Example:

```yaml
# pint disable rule/for
```

If you want to disable only individual instances of this check
you can add a more specific comment.

```yaml
# pint disable rule/for($key:$min:$max)
```

Where `$key` is `for` or `keep_firing_for`, and `$min` and `$max` are the humanized
values of the configured `min` and `max` durations (`0` if unset; for example `24h`
becomes `1d`, and `90m` becomes `1h30m`).

Example:

```yaml
# pint disable rule/for(for:5m:0)
```

## How to snooze it

You can disable this check until a given time by adding a comment to it. Example:

```yaml
# pint snooze $TIMESTAMP rule/for
```

Where `$TIMESTAMP` is either [RFC3339](https://www.rfc-editor.org/rfc/rfc3339)
formatted or `YYYY-MM-DD`.
Adding this comment will disable `rule/for` *until* `$TIMESTAMP`, after which
the check will be re-enabled.
