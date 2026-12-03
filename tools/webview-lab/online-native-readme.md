# HOJA WebView2 온라인 설치 후보판

Windows x64, WebView2 Runtime, .NET Framework 4.x 필요. 운영 승인 전 시험판입니다.

1. ZIP 전체를 풀고 Setup.exe를 실행합니다. 다른 프로세스가 포트 17439를 사용 중이면 안전하게 중단합니다.
2. 바탕화면의 '호자보드 WebView2' 바로가기로 실행합니다. 최초 설치 시 Windows 자동 시작 여부를 선택합니다.
3. 기존 WebView2판을 업데이트할 때 설정·자료를 보존합니다. 실제 다운로드 및 장치 시험은 현장 검증 대상입니다.

설치 위치: %LOCALAPPDATA%\TeacherToolsWebView2OnlinePilotNative\hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1
설치 경로는 버전 및 소스 커밋과 무관합니다. 신규 설치에서는 기존 호자보드 자료를 변경하지 않습니다. 이전 WebView2판 업데이트 시 기존 설치는 복구용으로 보존합니다.
자동 시작 변경은 설치된 Setup.exe를 --autostart-on 또는 --autostart-off 인수로 실행합니다(호자보드 종료 후).
시작 시 자동 업데이트를 설정에서 켜거나 끌 수 있습니다. 네이티브 운영 피드는 아직 게시되지 않았으며 수업 중 수동 업데이트는 지원하지 않습니다. OS 보안 정책을 해제하지 마세요. 자체 업데이트 서명·해시 검증은 유지합니다.

## 고정 실행 파일 정책
최초 승인 설치 ZIP은 원본 그대로 보존합니다. 일반 업데이트는 기존 HTML/CSS/JS/이미지 및 웹 리소스만 변경합니다. Setup.exe, payload/bin 전체, 책 읽어주기 실행 파일이 포함된 asset-book-reader-host.zip은 고정합니다. 네이티브 변경이나 새 파일 경로가 필요한 경우 별도 수동 설치판으로 검토합니다.
개발자: python tools/webview-lab/native_update_candidate.py <원본설치폴더> <웹변경오버레이> <출력폴더> --overlay
오버레이는 payload 기준 상대경로와 증가한 release.json 버전으로 구성합니다. 출력은 미서명 후보이며 운영 피드 게시가 아닙니다. 기존 설치 ZIP 및 검토 대상 바이너리는 다시 빌드하지 않습니다.
