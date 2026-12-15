## tango:Subject
- this document is `Gate` of `quest`

## tango:See
- see `domain` from `consumer/pkg/domain`
- see `expression` from `tangostd/expression`

## tango:Rules
- `valid submission` uses `expression`.`IsTrue` with {value: true}
- `no oracle` uses `domain`.`Violated` with {gate: ctx["gate"], id: "oracle"}
- `assertions unjustified at limit` uses `domain`.`Violated` with {gate: ctx["gate"], id: "depth-limit"}
- `assertion depth insufficient` uses `domain`.`Violated` with {gate: ctx["gate"], id: "depth"}
- `runtime gap unjustified at limit` uses `domain`.`Violated` with {gate: ctx["gate"], id: "runtime-limit"}
- `runtime incomplete` uses `domain`.`Violated` with {gate: ctx["gate"], id: "runtime"}
- `static gap unjustified at limit` uses `domain`.`Violated` with {gate: ctx["gate"], id: "static-limit"}
- `static branches missing` uses `domain`.`Violated` with {gate: ctx["gate"], id: "static"}
- `required CRI unmet` uses `domain`.`Violated` with {gate: ctx["gate"], id: "required"}

## tango:Cases
- in case of `제출 통과`
  1. `valid submission` is a general rule
  2. `no oracle` is a counter rule, level review
  3. `assertions unjustified at limit` is a counter rule, level review
  4. `assertion depth insufficient` is a counter rule, level fail
  5. `runtime gap unjustified at limit` is a counter rule, level review
  6. `runtime incomplete` is a counter rule, level fail
  7. `static gap unjustified at limit` is a counter rule, level review
  8. `static branches missing` is a counter rule, level fail
  9. `required CRI unmet` is a counter rule, level review
  10. don't `valid submission` when `no oracle`
  11. don't `valid submission` when `assertions unjustified at limit`
  12. don't `valid submission` when `assertion depth insufficient`
  13. don't `valid submission` when `runtime gap unjustified at limit`
  14. don't `valid submission` when `runtime incomplete`
  15. don't `valid submission` when `static gap unjustified at limit`
  16. don't `valid submission` when `static branches missing`
  17. don't `valid submission` when `required CRI unmet`
  18. supersede in order: `no oracle` > `assertions unjustified at limit` > `assertion depth insufficient` > `runtime gap unjustified at limit` > `runtime incomplete` > `static gap unjustified at limit` > `static branches missing` > `required CRI unmet`
