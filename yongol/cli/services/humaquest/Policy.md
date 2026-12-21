# 응답 분기 면제와 검증 증거 등급

응답 분기가 없는 API는 일괄 면제하지 않는다. 근거와 분기가 있어야 등급 1, 실행 자료가 있으면 등급 2, 실측한 줄을 전부 실행하고 분기까지 연결했을 때만 등급 3이다.

## tangdown:주제
- 이 문서는 `humaquest` 의 `Policy` 이다

## tangdown:참조
- `비교` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `전부 면제` 은 {value: 맥락["excluded"], target: 맥락["branches"]} 을 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다
- `분기 없음` 은 {value: 맥락["branches"], target: 0} 을 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다
- `독립 근거` 은 {value: 맥락["oracle"]} 을 기준으로 하는 `비교`.`IsTrue` 쓰는 규칙이다
- `실행 자료` 은 {value: 맥락["runtime"]} 을 기준으로 하는 `비교`.`IsTrue` 쓰는 규칙이다
- `완전 실행` 은 {value: 맥락["percent"], target: 100} 을 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다
- `측정 없음` 은 {value: 맥락["total"], target: 0} 을 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다
- `분기 연결 누락` 은 {value: 맥락["bound"]} 을 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `EndpointExempt` 의 경우에
  1. `전부 면제` 은 일반 규칙이다
  2. `분기 없음` 은 예외 규칙이다
  3. `분기 없음` 이면 `전부 면제` 무효다

- `EvidenceAvailable` 의 경우에
  1. `독립 근거` 은 일반 규칙이다
  2. `분기 없음` 은 예외 규칙이다
  3. `분기 없음` 이면 `독립 근거` 무효다

- `Executed` 의 경우에
  1. `실행 자료` 은 일반 규칙이다

- `CoverageComplete` 의 경우에
  1. `완전 실행` 은 일반 규칙이다
  2. `측정 없음` 은 예외 규칙이다
  3. `분기 연결 누락` 은 예외 규칙이다
  4. `측정 없음` 이면 `완전 실행` 무효다
  5. `분기 연결 누락` 이면 `완전 실행` 무효다
