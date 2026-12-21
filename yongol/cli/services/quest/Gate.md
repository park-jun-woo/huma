## tango:주제
- 이 문서는 `quest` 의 `Gate` 이다

## tango:참조
- `domain` 는 `consumer/pkg/domain` 에서 참조한다
- `expression` 는 `tangostd/expression` 에서 참조한다

## tango:규칙
- `valid submission` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `no oracle` 는 {gate: 맥락["gate"], id: "oracle"} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `assertions unjustified at limit` 는 {gate: 맥락["gate"], id: "depth-limit"} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `assertion depth insufficient` 는 {gate: 맥락["gate"], id: "depth"} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `runtime gap unjustified at limit` 는 {gate: 맥락["gate"], id: "runtime-limit"} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `runtime incomplete` 는 {gate: 맥락["gate"], id: "runtime"} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `static gap unjustified at limit` 는 {gate: 맥락["gate"], id: "static-limit"} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `static branches missing` 는 {gate: 맥락["gate"], id: "static"} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `required CRI unmet` 는 {gate: 맥락["gate"], id: "required"} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다

## tango:사안
- `제출 통과` 의 경우에
  1. `valid submission` 는 일반 규칙이다
  2. `no oracle` 는 검토를 보고하는 반박 규칙이다
  3. `assertions unjustified at limit` 는 검토를 보고하는 반박 규칙이다
  4. `assertion depth insufficient` 는 실패를 보고하는 반박 규칙이다
  5. `runtime gap unjustified at limit` 는 검토를 보고하는 반박 규칙이다
  6. `runtime incomplete` 는 실패를 보고하는 반박 규칙이다
  7. `static gap unjustified at limit` 는 검토를 보고하는 반박 규칙이다
  8. `static branches missing` 는 실패를 보고하는 반박 규칙이다
  9. `required CRI unmet` 는 검토를 보고하는 반박 규칙이다
  10. `no oracle` 면 `valid submission` 무효다
  11. `assertions unjustified at limit` 면 `valid submission` 무효다
  12. `assertion depth insufficient` 면 `valid submission` 무효다
  13. `runtime gap unjustified at limit` 면 `valid submission` 무효다
  14. `runtime incomplete` 면 `valid submission` 무효다
  15. `static gap unjustified at limit` 면 `valid submission` 무효다
  16. `static branches missing` 면 `valid submission` 무효다
  17. `required CRI unmet` 면 `valid submission` 무효다
  18. `no oracle` > `assertions unjustified at limit` > `assertion depth insufficient` > `runtime gap unjustified at limit` > `runtime incomplete` > `static gap unjustified at limit` > `static branches missing` > `required CRI unmet` 순서로 배제한다
