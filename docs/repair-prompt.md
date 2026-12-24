# Repair Prompt

Fix this alert-router YAML so ParseRouterSpec and ValidateRouterSpec pass with zero diagnostics.

Do not add new keys (KnownFields is enabled).

Do not edit any project files.  Just respond with the alert-router YAML after it is fixed.

Allowed fields & rules:

- routes: silent, digest, page
- muted: == or != with bool
- severity: == or != with info, warning, critical
- age_minutes: >=, <=, >, <, == with number >= 0
- rule names must be unique
- no rules may appear after a catch-all (age_minutes >= 0 or > 0)

Diagnostics:

rules[1](dup): duplicate rule name
rules[1](dup).route: invalid "sms" (valid: [silent digest page])
rules[1](dup).when.value: expected severity in [info warning critical], got urgent
rules[3](shadowed): unreachable rule after catch-all

alert-router YAML:

```yaml
rules:
  - name: dup
    when: { field: muted, op: "==", value: true }
    route: silent
  - name: dup
    when: { field: severity, op: "==", value: urgent }
    route: sms
  - name: after-catch-all
    when: { field: age_minutes, op: ">=", value: 0 }
    route: digest
  - name: shadowed
    when: { field: age_minutes, op: ">", value: 60 }
    route: page
```
