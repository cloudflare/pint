---
layout: default
parent: Checks
grand_parent: Documentation
---

# pint/comment

You will only ever see this check reporting problems if you have a file
with a comment that looks like one of pint control comments
(see [page](../../ignoring.md)) but pint cannot parse it.

This happens for example when a control comment is missing required arguments,
has an invalid snooze timestamp, or has unexpected trailing text.

Valid control comments:

```yaml
# pint disable promql/series(my_metric)
# pint snooze 2099-01-01 promql/series(my_metric)
# pint ignore/line
```

Invalid control comments:

```yaml
# pint disable
# pint snooze invalid-date promql/series(my_metric)
# pint ignore/line extra text
```

## Configuration

This check doesn't have any configuration options.

## How to enable it

This check is enabled by default.

## How to disable it

You cannot disable this check.
