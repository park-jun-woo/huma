## tango:Subject
- this document is `Loop` of `quest`

## tango:See
- see `domain` from `consumer/pkg/domain`

## tango:Provides
- provides `Loop`
  1. do `domain`.`LiveGates` with {session: ctx["query"]["session"], out: ctx["query"]["out"], model: ctx["query"]["model"], limit: ctx["query"]["max-items"], measure-only: ctx["query"]["measure-only"]} into {gates: ctx["gates"]}
  2. for each `gate` in ctx["gates"]
    1. do `domain`.`Approve` with {gate: ctx["gate"]} when `제출 통과`
    2. do `domain`.`Verdict` with {gate: ctx["gate"], result: judgments["제출 통과"]} into {verdict: ctx["verdict"]}
    3. do `domain`.`Resolve` with {gate: ctx["gate"], verdict: ctx["verdict"]}
