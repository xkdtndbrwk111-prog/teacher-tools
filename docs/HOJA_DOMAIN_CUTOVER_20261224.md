# HOJA 대표 도메인 실제 전환 — 2026-12-24 KST

PO 최종 승인 후 Cloudflare 연결된 Chrome에서 직접 수행. 운영판은 검증된 candidate cd719514의 Direct Upload 배포본. 주요 HTTPS 검증 [51541302635](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/51541302635) SUCCESS.

## 변경값과 확인
- Free zone의 기존 apex A 192.0.2.1 proxied Auto를 Pages custom domain 활성화 마법사로 CNAME @ → hoja-domain-preview.pages.dev proxied Auto 변경. Pages Custom domains: hoja.kr 활성, SSL 사용됨. 기존 NS, www A 192.0.2.1 proxied Auto, play A DNS-only, games/play-dns Worker 레코드 미변경. 무료 플랜 유지.
- 최초 리디렉션 (http.host eq "hoja.kr" or http.host eq "www.hoja.kr"), dynamic concat("https://xkdtndbrwk111-prog.github.io/teacher-tools", http.request.uri.path), 302 preserve query. 검증 전에 기존 사이트 유지하며 인증서 HTTP validation의 /.well-known/ 경로만 임시 제외. 참고 https://developers.cloudflare.com/pages/configuration/debugging-pages/ . DNS 확인 후 Active/SSL 확인.
- 최종 기존 단일 규칙을 수정: 이름 HOJA village - www to canonical domain; 식 (http.host eq "www.hoja.kr"), dynamic concat("https://hoja.kr", http.request.uri.path), 302 preserve query, 첫 번째, 사용됨. 기존 apex HTTP는 실제 HTTP 301 HTTPS upgrade 확인, 추가 zone-wide 설정 불필요.
- Chrome: https://hoja.kr/ 직접 접속(주소 유지), https://www.hoja.kr/hanja/?check=domain → https://hoja.kr/hanja/?check=domain, http://hoja.kr → https. 교실매니저·한자·설치 화면 정상. 학급생활 버튼 및 읽기전용 상태/발송 disabled 확인. Windows 1.66.75, APK 0.18-beta1 공식 legacy 다운로드 링크 및 QR 정상. 다운로드/설치·실사용 원장·실제 로그인/데이터 저장은 미실행.
- CI audit 51541053963: preview 17/17 exact, apex 12/17 exact, apex HTML 5개 byte 차이. 51541173744 read-only 진단: Cloudflare Insights가 한 줄 beacon을 삽입. 51541302635: 한 번만 허용되는 관찰된 Cloudflare beacon 제외 후 apex 17/17 및 preview 17/17 일치; 나머지 전체 bytes exact. 모든 noindex 보존(검색 노출은 별도 결정), HTTP redirect 3/3, 기존 GitHub hub 200, old class-life modules 미제공(HTML fallback) 두 origin 모두 확인. 기존 zone analytics 설정 변경 없음.
- 기존 GitHub Pages main·배포 및 기존 자동 업데이트 파일 경로 유지. 새 Cloudflare Pages는 현 Direct Upload 후보판으로 **자동 배포 연결 미구현**; 다음 코드 변경을 기존 GitHub Pages에 반영해도 새 도메인에 자동 반영되지 않음. 별도 자동배포 승인 후 안전한 브랜치/권한/토큰 최소화 검토. 기존 OAuth/Google Cloud 설정·학생 데이터·폰서버 코드 변경 없음. 실제 OAuth/Sheets 로그인 저장과 설치된 보드·폰 실기 acceptance 별도.

## 롤백
이상 시 기존 단일 rule 이름/식/대상/302/query를 위의 최초 값대로 복원한 후 필요할 경우 Pages custom domain 삭제 및 apex A 192.0.2.1 proxied Auto 복구, 확인. www와 게임 레코드 및 NS는 그대로. 기존 GitHub Pages 독립 주소는 즉시 이용 가능. 사용자 데이터 이전·삭제하지 않음.
