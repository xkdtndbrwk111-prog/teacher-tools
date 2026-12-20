# P5 USB 자동 등록 (2026-12-20, 후보 · 현장 시험 전)

교사 동작: PC에서 **등록** → 휴대폰에서 **승인**. 8자리 코드 입력과 보드 ID 끝 8자리 확인은 없어집니다.
기존 8자리 코드 흐름은 관리자 진단 안의 예비 수단으로만 남습니다.

기준: teacher-tools `fde9e0d8` (통합 브랜치의 P5 파일과 같음). 브랜치 `candidate/p5-usb-pairing-20261220`.

## 보드(PC) 쪽 계약 — USB 루프백(127.0.0.1:28866, ADB forward)에서만

| 호출 | 내용 | 응답 |
|---|---|---|
| `POST /board/v1/pair/usb-request` `{"boardId":"<48 hex>"}` | 지금의 코드 요청과 같은 대기 요청을 만듭니다 (origin=usb-loopback) | 200 `{"requestId","claim","state":"waiting-phone","expiresIn":120}` / 409 `pairing busy` (다른 요청·코드 창이 살아 있음) / 403 `pairing unavailable` / 400 |
| `GET /board/v1/pair/usb-request/<requestId>` | 상태 조회 | 200 `{"state":"waiting-phone"\|"approved"\|"rejected"\|"expired"}` (모르는 ID도 `expired`) |
| `POST /board/v1/pair/claim` `{"requestId","claim"}` | **기존 claim 그대로** (같은 pin/TLS/DPAPI/릴레이 발급) | 200 `{"token","boardId","classId","classLabel"}` / 403 |

- Wi-Fi LAN 리스너(…:28864)는 이 경로를 처리하지 않습니다(dual 모드 403, 비 dual 404).
- **계약 보완(보안):** 응답에 `claim` 비밀값이 들어갑니다. 요청을 보낸 연결만 claim 할 수 있게 하는 기존 장치입니다. 보드는 이 값을 claim 때 그대로 보내야 합니다.

## 휴대폰(관리 루프백 API, Bearer) 쪽

| 호출 | 내용 |
|---|---|
| `POST /v1/board/pair/pending` | 대기 요청. 이제 `"origin":"usb-loopback"\|"code"` 포함 (거절된 요청은 안 보임) |
| `POST /v1/board/pair/usb-approve` `{"requestId","classId","classLabel","replace"}` | 승인. 학급에 다른 보드가 있으면 `replace:false` → 409 `revoke existing binding before changing class` (A11-P01). `replace:true` → 기존 `revokeBoard`와 미정산 보호(A11-P02) 후 승인 |
| `POST /v1/board/pair/usb-reject` `{"requestId"}` | 거절. 보드는 만료 전까지 `rejected`를 봄. 새 요청 가능 |

## 보안 규칙
- USB 루프백 리스너에서만 받음, 한 번에 하나, 2분 만료, 휴대폰 승인 필수(자동 승인 없음).
- 코드 흐름과 USB 흐름은 서로의 요청을 승인·응답할 수 없음(빈 코드 포함).
- 같은 보드의 재등록(토큰 분실)은 replace 없이 가능하고, 이전 토큰은 무효가 됨.

## 셸 출처 확인 (PO 승인 2026-12-20, 브랜치 `candidate/p5-usb-attest-20261220`)
- 보드는 `usb-request` 성공 직후 `adb shell am broadcast`로 requestId를 앱에 보냅니다(정확한 형식은 휴대폰 문서와 공유 메모).
- 앱 리시버는 보내는 쪽이 `WRITE_SECURE_SETTINGS`를 가졌을 때만 받습니다(shell은 가짐, 일반 앱은 못 가짐). 받으면 관리 API `POST /v1/board/pair/usb-attest {"requestId"}`로 P5에 알립니다(관리 토큰은 앱만 가짐).
- P5: 확인되지 않은 USB 요청은
  - 승인할 수 없음(409 `pairing unavailable`), `pending`에 `"attested":false`로만 보임(휴대폰은 띄우지 않음),
  - **새 요청을 막지 않음**(새 요청이 그 자리를 대체 → 이전 id는 `expired`),
  - 10초(`usbAttestGrace`) 안에 확인되지 않으면 만료.
- 확인된 요청만 `pairing busy`로 다른 요청을 막고 2분 동안 유지됩니다.
- 남는 위험: 악성 앱이 요청을 반복해 진짜 PC의 요청을 확인 직전에 대체하는 방해(DoS)는 가능합니다. 이 경우 진짜 PC는 `expired`를 보고 다시 요청해야 합니다. 보드 등록을 빼앗는 것은 불가합니다(그 id는 확인될 수 없음).

## 남은 위험 (첫 후보 7717be82 기준 보고 — 위 확인 단계로 해소)
- **휴대폰 안의 다른 앱:** 127.0.0.1:28866은 같은 휴대폰의 다른 앱도 접속할 수 있습니다. 교사가 PC에서 "등록"을 누른 바로 그때 악성 앱이 먼저 요청하면, 교사가 그 요청을 승인할 수 있습니다(진짜 PC는 `pairing busy`). 지금 코드 흐름은 휴대폰 화면의 8자리 코드가 이를 막았습니다.
  - P5에서 접속한 쪽이 adbd(shell)인지 확인할 방법은 확인하지 못했습니다(Android 10+ 앱은 `/proc/net/tcp`를 못 읽음).
  - 제안: 보드가 요청 직후 `adb shell am broadcast`로 requestId를 앱에 보내고, 앱 리시버는 보내는 쪽 권한 `WRITE_SECURE_SETTINGS`(shell은 가짐, 일반 앱은 못 가짐)를 요구합니다. 그 확인이 온 요청만 승인 화면에 띄웁니다. 보드 쪽 작업이 필요해 이번 후보에는 넣지 않았습니다.
