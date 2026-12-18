# 서버풀 P3 실기기 시험 도구

운영 앱과 다른 디버그 패키지 `kr.hoja.serverpool.p3`가 S25의 포그라운드 서비스와 후보 Go 서버를 소유한다. 시험 키는 매 실행마다 무작위로 생성해 앱 개인 저장소와 호스트 임시 디렉터리에만 보관한다. ADB는 앱 설치·제어와 표본 수집용이며 HTTP 및 서버풀 HMAC 통신은 지정한 사설 Wi-Fi 주소로 직접 보낸다. 학생 개인정보·Supabase·운영 앱 데이터는 사용하지 않는다.

시험 서버는 Android 후보 `cf7a9b5`의 `serverpool` HMAC 어댑터, `live.Round` 회차 코어와 `legacygame` 물리 코드를 가져다 쓴다. 변경한 코드는 이 시험용 HTTP 래퍼와 Android 껍데기다. 모의 `counter`, LIVE 상태 중계, 30Hz legacy 물리 `legacy`를 별도로 측정한다. 래퍼의 HTTP 경로와 가상 입력은 시험용이므로 설치된 실제 제품의 전체 네트워크 경로 또는 미니게임 콘텐츠의 성능과 동등하다고 볼 수 없다. 40·60명은 각 최대 30명의 회차 둘을 한 폰에 배치하며 단일 40·60명 회차가 아니다.

`p3-controller.mjs`는 순차·동시 입장을 별도 측정하고 1인당 모의 점수 1Hz 또는 LIVE/물리 입력 5Hz를 보낸다. 각 참가자에게 동시에 진행 중인 요청을 하나로 제한하며 요청이 다음 주기를 넘기면 미전송으로 센다. 성공 지연의 백분위와 계획 대비 성공률을 함께 본다. 30초 부하 결과는 장기 정원 승인 근거가 아니며 Mac의 한 무선 인터페이스는 다수의 실제 단말을 대신하지 못한다. 시험 앱은 화면·배터리 상태, 앱 및 자식 프로세스 RSS/CPU 원시값을 개인 저장소에 기록하여 USB 분리 중에도 수집한다. 초기 counter/LIVE 부하는 30초 간격, 이후 물리 엔진과 장시간 시험은 5초 간격이다. 부분 wake lock은 최대 3시간으로 제한한다.

실행 준비: Android 후보의 `core` 디렉터리에서 `go build -tags=hoja_dev -buildmode=pie`로 이 디렉터리의 `p3-server.go`를 빌드해 `android/app/src/main/jniLibs/arm64-v8a/libhoja_server.so`에 둔다. Go 모듈은 Android 후보의 `core/go.mod`를 사용한다. Java 17, Android SDK 36, Gradle 8.11.1로 `gradle -p tools/serverpool-p3/android assembleDebug` 후 P3 패키지만 설치한다. 구체적인 시험 명령과 결과, 배터리 조건은 P3 결과 보고서에 기록한다. 바이너리·시험 키는 Git에 추가하지 않는다.

`failure-guard.mjs`는 장애 시 신규 배정을 막고 대기 예약만 회수하며, 진행 중 예약은 별도의 신뢰된 fencing 및 결과 저장·수신 확인을 검증할 때까지 유지하는 후보 설계다. 실제 배정 경로에 연결되거나 외부 증거 검증기가 구현된 것은 아니다. 실제 자동 인계와 복수 폰 장애 시험은 별도 작업이다.
