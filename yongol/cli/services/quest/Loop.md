## tangdown:주제
- 이 문서는 `quest` 의 `Loop` 이다

## tangdown:참조
- `domain` 는 `consumer/pkg/domain` 에서 참조한다

## tangdown:업무
- `Loop` 를 한다면
  1. {session: 맥락["query"]["session"], out: 맥락["query"]["out"], model: 맥락["query"]["model"], limit: 맥락["query"]["max-items"], measure-only: 맥락["query"]["measure-only"]} 로 `domain`.`LiveGates` 해서 {gates: 맥락["gates"]} 에 쓴다
  2. 맥락["gates"] 의 각 `gate` 에 대하여
    1. `제출 통과` 면 {gate: 맥락["gate"]} 로 `domain`.`Approve` 한다
    2. {gate: 맥락["gate"], result: 판정["제출 통과"]} 로 `domain`.`Verdict` 해서 {verdict: 맥락["verdict"]} 에 쓴다
    3. {gate: 맥락["gate"], verdict: 맥락["verdict"]} 로 `domain`.`Resolve` 한다
