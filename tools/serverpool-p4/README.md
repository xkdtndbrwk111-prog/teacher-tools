# P4 엔진 단독 시험 후보

운영 앱과 분리된 `kr.hoja.serverpool.p4` 디버그 서비스가 지정된 GitHub Actions 산출물의 Android ARM64 바이너리를 `bench` 모드로 실행한다. 서비스는 10·20·30명 한 조건씩 별도 프로세스로 실행하고 앱 개인 저장소에 로그 및 전원·자원 표본을 기록한다. ADB는 설치·제어·로그 수집에만 사용한다. 네트워크 부하는 발생시키지 않는다. 공식 게임 소스, 규칙, HUD 및 기존 서버 앱은 수정하지 않는다.

검증과 결과는 [P4_RESULTS.md](P4_RESULTS.md), 원시 결과는 `results`에 있다. 이 코드는 네트워크 서버나 서버풀 연결을 구현하지 않는다. 실제 Wi-Fi HTTP·WebSocket 부하, 결과 보전, 서버풀 연동 및 긴 화면 OFF 시험은 별도 완료해야 한다.

재현 시 GitHub Actions 실행 `48931454429`의 산출물 `16598253551`을 받고 ZIP digest, 내부 `SHA256SUMS`, `SOURCE_COMMIT`을 확인한 다음 `engine-android-arm64`를 무시된 `android/app/src/main/jniLibs/arm64-v8a/libhoja_server.so`에 복사한다. Java 17, Android SDK 36, Gradle 8.11.1을 사용하여 `gradle -p tools/serverpool-p4/android assembleDebug`로 빌드한다. APK 안에서 추출한 바이너리의 SHA-256이 산출물과 같은지 확인한 뒤 별도 P4 패키지만 설치한다. 키·APK·생성 바이너리를 Git에 기록하지 않는다.

설치 후 `node tools/serverpool-p4/bench-device.mjs adb=/path/to/adb serial=SERIAL out=/path/to/events.jsonl resources=/path/to/resources.jsonl`로 실행한다. 결과 처리 시간은 빠르게 실행하는 논리 모의 벤치마크이며 30Hz legacygame 또는 실제 30명 연결 부하와 혼동하지 않는다.
