---
layout: default
parent: Checks
grand_parent: Documentation
---

# rule/owner

This check can be used to enforce rule ownership comments used by `pint watch`
command when exporting metrics about problems detected in rules.

If you see this check reporting problems it means that either `--require-owner`
is enabled and a rule is missing an ownership comment, or a `# pint file/owner`
/ `# pint rule/owner` comment does not match `owners.allowed`.

To set a rule owner add a `# pint file/owner $owner` comment in a file, to set
an owner for all rules in that file. You can also set an owner per rule, by adding
`# pint rule/owner $owner` comment around given rule.

Example:

```yaml
# pint file/owner bob

- alert: ...
  expr: ...

# pint rule/owner alice
- alert: ...
  expr: ...
```

## Configuration

This check can optionally be configured with a list of allowed owner names
using the `owners` configuration block, see [Owners](../../configuration.md#owners)
for details.

## How to enable it

This check is enabled only if you pass `--require-owner` flag to `pint lint`
or `pint ci` commands.

## How to disable it

Remove `--require-owner` flag from pint CLI arguments.
