# P6 실기기 시험 지원 키트 — Codex 인계
시험 전용. P5 원본 후보 ab27977c / 게임 9bdc8aee / Board 후보와 독립. 기존 앱, 데이터, ADB 전체 설정, LAN 게임 관리 포트에 손대지 않는다. **기기 연결과 상태 확인, 실제 Wi-Fi HTTP/터치 시험만 자동화**하며, P5 실제 예약기·게임 연결을 대체하지 않는다.

## 0. 준비
Windows PC에 Python 3.9+와 adb(platform-tools)가 있어야 한다. USB 디버깅을 각 폰에서 사용자 승인한다. 기존 실행 중인 시험과 겹치지 않는 시간에 수행한다. 데스크톱(유선)과 노트북(Wi-Fi)의 IPv4 주소 및 동일 공유기 여부를 확인한다. iPad Pro 11형 4세대, iPad Pro 10.5형은 Safari 사용. 학교망과 별도 결과 기록. 기종 이름 감지: Pixel / SM-F731* / SM-S931* (밑줄 형식 SM_F731N / SM_S931N도 지원). 실제 model 값이 다르면 도구가 HOLD; 코드에서 별칭 확인 후 수정한다.

## 1. 읽기 전용 점검 (세 폰 모두 ADB device)
```powershell
cd tools/serverpool-p6-field
python p6_lab.py inventory --out inventory.json
```
OS/SDK/ABI, Wi-Fi IPv4, 모델, 승인 상태만 수집. 시리얼 번호를 저장하지 않는다. IP는 사설 주소라도 외부 공개 기록에서 제거할 것. 다른 장치가 있어도 세 목표 장치만 선택하고 같은 모델 중복은 HOLD.

## 2. 60분 화면 OFF 관찰
실제 화면을 직접 끈 후 실행. 화면 켜기/끄기·설정 변경·서버 설치 자동화하지 않는다.
```powershell
python p6_lab.py monitor --minutes 60 --interval 30 --out screen-off-usb.jsonl
```
세 기기 병렬 샘플, 화면 상태·wakefulness·충전·배터리·배터리 온도·uptime·MemAvailable. 샘플 누락, 불명확, 재부팅, OFF 외 상태를 구분한다. 전체 ADB 명령이 반복되므로 deep Doze, 실제 서버 유지 또는 배터리-only 무선 운용 증거가 아니다. 서버 실기기 연결 시험은 Codex가 별도 운영 후보와 함께 수행한다. 1분 smoke 먼저 가능. Z Flip5 닫힌 상태는 별도 기록.

## 3. 실제 LAN 연결 시험
CI의 field-kit-TEST-ONLY artifact에서 lanprobe-android-arm64 및 lanprobe-windows-amd64.exe와 SHA256SUMS를 내려받는다. Android 바이너리는 시험용 shell 실행으로 Pixel1 호환성 미검증. Windows에서:
```powershell
python p6_lab.py lan --android-bin .\lanprobe-android-arm64 --sha256 <SHA256SUMS에서 해당 파일 값> --pc-ip <유선 또는 무선 PC 사설 IPv4> --minutes 5
```
ADB는 바이너리 전송/실행/종료에만 사용. 실제 통신은 폰 wlan0 사설 IP에 직접 연결. 각 폰 URL을 데스크톱, 노트북, 아이패드 2대 Safari에서 열고 20회 시험, 터치/회전 확인. URL은 일회용 토큰 포함, 시험 종료 후 공유하지 않음. PC에서도 독립 시험:
```powershell
.\lanprobe-windows-amd64.exe -bind <PC IPv4> -name wired-pc -ttl 300
```
다른 PC는 -name wifi-pc 사용. Windows 방화벽 차단 시 기존 정책을 우회하지 말고 HOLD 및 원인 기록. LAN probe는 임의 private bind에 최대 15분간 GET HTML/ping만 제공, P5/game API 없음, 브라우저 사운드/실제 게임/학생 인증 검증 아님. 포트 충돌 또는 wlan0 주소 불명확하면 중단. Ctrl+C/TTL 만료 후 이번 생성 경로의 프로세스·파일만 정리; ADB 연결이 끊긴 경우 기록된 경로 확인 후 수동 정리(다른 작업 경로 삭제 금지). IP/토큰/시리얼/개인 데이터 원시 공개 금지.

## 4. 결과 양식과 다음 시험
RESULT_TEMPLATE.md에 표기. 연결 PASS 후 실제 후보의 학생 접속 포트·보드 인증·P5 예약기 통합은 Codex/GPT가 §50 계약으로 검증한다. 먼저 Pixel 1 메인+S25 게임+아이패드 2대 한 경기, 그 다음 Flip5 교체. 3기기 호환성/네트워크 진단과 실제 게임 성능, 학교망 운영 정원을 혼동하지 않는다. Pixel1 OS 및 Go runtime 호환성은 설치/실행 증거로만 판단. 운영 배포 없음.
