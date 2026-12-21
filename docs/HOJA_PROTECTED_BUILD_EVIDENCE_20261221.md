# 2026-12-21 학교 V3 비교 증거 — 보호 빌드 등록

PO 지시: **두 원본 빌드는 삭제 금지 증거 후보**로 지정한다. 일반 Actions 저장용량 정리 대상에서 제외한다. 자동 만료를 막는 설정 변경이나 영구 바이너리 백업이 완료됐다는 뜻은 아니다. 운영 출시 승인 아님.

## 1. 고정 식별자 (GitHub CI 로그 및 artifact API 대조)

| 항목 | A — 오전 학교 성공판 | B — 오후 V3 탐지판 |
|---|---|---|
| teacher-tools commit | `bdd602263da3960c09c374c8d998582a7be2cd2a` | `cd570f8ac3fea68ec811d5b36242618938c76e93` |
| branch | candidate/teacher-integration-20261219 | candidate/integ-room-cancel-20261221 |
| CI | [50635546387](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50635546387), 6/6 | [50708602965](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50708602965), 6/6 |
| artifact ID | 17370660156 | 17399447095 |
| ZIP bytes | 13576929 | 13580575 |
| 원본 GitHub ZIP SHA256 | `857e8209ba8648cb2c210293626e110f938cbfb67e5742750f597fca1146dc9f` | `35057795dd92d2ba31f1c01735fcf92dc764bcc2acf33054c04b33512950a17e` |
| launcher SHA256 | `cea8c7db0e6db773388496c29c231453377fc352192bccbd1af4891f756f083c` | `179242d143b2e5f46c41e573735bab582109287aa1934287b613e1529b82d1fd` |
| 내장 브로커 SHA256 | `cac33e0c8dc42ab63b68d01ce2cf13fb8282f92d412e628be259b9f210ee3f61` | `9624241d2b2efce0c765b2f36f2cb50cda227833aeaf4e94c7a989ae44e6ed0f` |
| field-inventory SHA256 | `efb92cb486bbfc040d2ea6af06a43bed28bf908a6a8aac6fe19f7f68e146d52e` | `5e5a32114f5e83a9b48819b415eb50ce130bd45479d956c1149b4eb6b6d3ad03` |
| 만료 예정 KST | 2027-01-03 23:15:50 | 2027-01-04 10:42:51 |
| 학교 실행 결과 | 오전 성공 및 업데이트 후 재시험 성공 | 실시간 탐지, native bridge 초기화 실패 |

양쪽 브로커는 동일 커밋 독립 빌드 2회 해시 일치라는 CI 근거가 있다. 런처 자체 재현성까지 보장하는 것은 아니다. [소스 변경 비교](https://github.com/xkdtndbrwk111-prog/teacher-tools/compare/bdd60226...cd570f8a). 격리된 현장 파일의 전체 해시는 별도 대조 필요.

## 2. 관련 APK 원본도 보존

- 기존 학교 성공 APK: Android `313583030a516c1037c732931bdf86696a73192e`, artifact 17369881836, SHA256 `697c61795f7499a3ff28b7be80e443473fa8b333fffb9c3dc8287372a4e204e4`. 실제 내장 P5 bc6bf3b5, game 6e34cc8. 키트 inventory의 P5 표기는 fde9e0d8로 차이가 있음.
- 4인 재시험 로컬 APK: Android `2a8ab95014919ee963b57220a36013d89320aaf4`, P5 `de13698437b997db19959e7d9179522a0dd07d13`, game `8e74f5028d87ccc24aadf986bd93980ac4ca6652`, SHA256 `0a884872adfcef3b79209cb8a3a12e1fca8fbdb7256a87a02546156c4f6022d2`. 키트 A와 실제 4인 시험. 별도 시험용 debug signer, 개인키 보존 안 함(기존 PO 결정).

## 3. 현장 비교 및 보존할 자료

- 12/17 이전 탐지명 Trojan/Win.Ekocit.C5537895. 12/21 12:19:50 V3 엔진 2026.12.21.02 업데이트, 13:23:36 클라우드 자동 분석 이벤트, 13:23:53 및 13:31:17 실시간 진단. 추가 확대 캡처에서 12/21 신규 진단의 전체 명칭도 **Trojan/Win.Ekocit.C5537895**로 확인(12/17과 동일). 진단 대상은 최종 EXE 이름이 아니라 `hockey-native-broker/9624241d2b2efce0c765b2f36f2cb50cda227833aeaf4e94c7a989ae44e6ed0f/*.tmp` 임시 파일이며, 해시 문자열은 상위 폴더명으로 CI의 내장 브로커 SHA256과 일치. 임시 파일 내용 자체의 해시는 미측정. 두 시각 모두 실시간 검사 각 2행; 치료 상태 상세는 잘려 있어 미확인.
- B ZIP 및 압축 해제 후 40개 파일 탐색기 검사 미탐지, 런처 실행 시 브로커 탐지. A는 업데이트 후에도 현장 보고상 정상.
- A+로컬 APK 4인 퍼즐버블 완주 및 후속 개설 성공, 한 참가자 최초 실시간 연결 문제 후 복구. 4인 에어하키는 심각한 지연 및 한 대진 중단으로 실사용 FAIL(PO 보고). 원인 미확정. 22인 및 클라우드 시험 통과로 해석 금지.
- ZIP 원본, field-inventory, CI 로그, 정확한 탐지명 및 V3 이벤트/진단 원본, 파일 검사 화면, SHA256 목록 보존. 비밀정보와 학생 개인정보 제외.

## 4. 삭제 금지 / 만료 대응

1. 위 두 Windows artifact ID와 구 APK artifact 17369881836을 용량 정리 또는 일괄 삭제에서 제외. 관련 커밋·브랜치·로그 출처도 보존. PO 별도 승인 없이 삭제, 덮어쓰기, 재빌드 대체 금지.
2. 학교 PC로 반출한 2-KIT-room-cancel-cd570f8a-artifact-17399447095 및 4-SCHOOL-SUCCESS-KIT-bdd60226-artifact-17370660156 ZIP 원본, APK 1·3, 문서 5, PARTS-SHA256.txt를 별도 비공개 백업에 복사하고 해시 대조. 사용자 다운로드 완료 보고는 있으나 이번 문서 작업에서 실제 로컬 파일 확인·복사·백업은 하지 못함. Actions 만료 전 반드시 별도 원본 보존 확인.
3. 탐지판은 오진 검토용 증거로만 취급하고 실행, 격리 복원, V3 예외 등록, 공개 배포 금지. 일반 GitHub Releases 또는 정식 배포 URL에 올리지 않는다. 보안 담당/안랩 공식 제출 경로 우선.
4. 문서 기록은 상세 식별자 보존이며 artifact의 자동 만료를 막지 않는다. 신규 기능 개발은 승인된 정상 환경에서 이어가고 최종 배포 후보 보안 검토를 별도로 진행한다.

- 추가 캡처 판독: 12/21 진단 대상이 임시 파일 단계임을 확인했지만, 생성 중 정적 검사인지 다른 탐지 방식인지, 최종 EXE 실행 여부는 이 화면만으로 확정하지 않는다. 12/17과 12/21 진단명 일치 자체가 동일한 탐지 규칙 또는 오진을 증명하지는 않는다.
