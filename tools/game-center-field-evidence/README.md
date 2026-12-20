# 21+봇 / 22인 현장 증거 기록 도구 (독립 후보)

[당면 계획](../../docs/HOJA_GAME_CENTER_FIELD_PREP_20261220.md)과 함께 사용한다. 승인된 실기 현장의 결과를 정리하기 위한 **오프라인 JSON 기록 확인기**다. 앱/기기/네트워크/Windows 원장에 접속하거나 설정을 바꾸지 않는다. 실기 테스트나 승인 대체 수단이 아니다. 기존 학교 설치 키트와 별도 산출물이다.

## 절차

Python 3.11 이상에서 이 폴더로 이동한 뒤:

```powershell
python field_evidence.py template --output field-report.json
python field_evidence.py check field-report.json
python -m unittest -v
```

- 템플릿의 --output은 UTF-8 신규 파일을 만들고 기존 기록은 덮어쓰지 않는다. 템플릿은 미기입 상태에서 반드시 INCOMPLETE_RECORD다. 실제 시험 담당자가 승인된 격리 데이터로 실측한 뒤 기록한다.
- environment=PHYSICAL은 실제 학교 기기 시험에만 사용한다. 합성 시험은 SYNTHETIC으로 기록한다. 인증 정보/실명/원장 내용/개인정보를 JSON이나 증거 이름에 넣지 않는다.
- pins는 최종 조합이 승인된 Board/Android/P5/Host/Game Center의 전체 40자리 SHA, artifact_sha256은 실제 사용한 파일의 64자리 SHA256. 특정 조합이나 artifact를 이 스크립트가 고정·검증하지 않는다. 검증된 별도 키트 및 담당자 기록을 확인한다.
- preflight 여섯 항목 PASS 전에는 실제 게임 시험 진행하지 않는다. PASS마다 별도 보안·승인·키트·시험 데이터·연결·복원 증거 이름을 기입한다. V3 HOLD 등의 상태를 임의 해제하지 않는다.
- 사례별 humans는 실제 그 시나리오에 참여한 서로 다른 인간 수, bots는 서버 권위 로그로 확인한 봇 수. 21명/22명 친구 및 교차 전환은 지원되는 방 정원/동시 방 제약에서 순환 참여할 수 있으며 동시 부하 여부는 별도 기록한다. 개인전 5종 순환(solo_rotation) 및 resource 시험은 전체 접속과 실제 동시 실행 여부를 증거에서 구분한다. hockey_teacher_21은 실제 21명+봇 1명, hockey_teacher_22는 22명+봇 0명; 기존 경기 규칙 검증 전 PASS 불가.
- v2에는 active_same_match_rejoin 항목을 추가했다. Bubble/Hockey 모두 진행 중 동일 host/match·동일 학생석·실제 입력 복구·새 grant/결제/시작 없음·원래 결과 receipt를 별도 입증해야 한다. 읽기 전용 정산 복구만 성공한 경우 이 항목은 HOLD/NOT TESTED. 기존 v1 보고서는 보존하고 v2 새 파일을 생성하여 검토된 증거만 옮긴다. 실제 입력 복구는 현재 후보 미확인, 새 게임을 재실행하여 통과시키지 않는다.
- solo_games는 stairs, bakery, bubble, hockey, dance의 실제 순환 검증 기록. 친구/교사 기본은 Bubble/Hockey, 기타 세 종목은 지원 판단·사유를 기록한다. optional은 미지원/미시험 사유와 승인 근거를 note에 남긴다. optional FAIL 역시 검토 전 HOLD. 시험 지원 상태에 따라 최종 합의된 시험표가 바뀌면 후보 검사 규칙을 함께 검토한다.
- 각 PASS의 evidence는 별도 저장된 비식별 증거의 이름(영문/숫자/._-만, 예: run21-hockey.json) 배열. 파일 실재·내용·해시를 자동 검증하는 것은 아니므로 담당자는 각 증거와 판정 근거를 직접 대조한다. 경기/원장/자원 측정의 상세값은 해당 증거에 기록한다. 성능 기준값은 아직 미확정이다.
- 출구 코드 0 = 기록 구조 및 필수 기입 완료(사람 검토 필요), 1 = 미완료/HOLD, 2 = 기록 형식 오류. 실제 PASS/출시 승인과 동의어가 아니다. 물리 게이트 미충족·합성 시험·미입력은 0으로 처리되지 않는다.

단위 테스트에 쓰는 완전한 샘플은 오직 메모리의 가짜 핀/증거를 사용한다. 실제 현장 PASS 보고서가 아니다.
