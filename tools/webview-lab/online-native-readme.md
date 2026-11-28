# HOJA WebView2 온라인 설치 후보판

Windows x64, WebView2 Runtime, .NET Framework 4.x 필요. 운영 승인 전 시험판입니다.

1. 기존 호자보드를 정상 종료합니다. 포트 17439가 사용 중이면 설치를 중단하며 기존 프로세스를 종료하지 않습니다.
2. ZIP 전체를 풀고 Setup.exe를 실행합니다.
3. 이후에는 설치된 Setup.exe를 --start 인수로 실행합니다. 설치 위치는 %LOCALAPPDATA%\TeacherToolsWebView2OnlinePilotNative\${root} 입니다.
4. 기존 운영판 데이터와 프로필은 변경하지 않습니다. 초기 설정/로그인은 직접 수행하며 실제 학생 데이터는 아직 이전하지 않습니다.

설치 경로는 버전 및 소스 커밋과 무관합니다. 다른 설치 파일로 기존 경로를 덮어쓰지 않습니다. 운영 자동 업데이트 피드, 바로가기, 자동 시작 및 Authenticode 서명은 별도 검증 전 미지원입니다. 현재 자동 업데이트 테스트는 시험 키를 사용합니다. 보안 정책을 해제하지 마세요.
