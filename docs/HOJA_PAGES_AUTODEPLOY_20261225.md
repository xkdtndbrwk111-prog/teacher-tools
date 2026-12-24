# HOJA Pages 검증 후 자동 배포 — 2026-12-25

기존 Cloudflare Direct Upload 프로젝트 `hoja-domain-preview`의 production branch main(Cloudflare 측 이름)에만 검증된 정적 파일을 Wrangler로 업로드. 실제 GitHub main과 독립. DNS/Worker/NS/SSL/레거시 GitHub Pages/서명된 Windows·Android 배포/Google 설정은 변경하지 않는다.

- GitHub 소스 분기 `candidate/hoja-domain-20261224`에서 정적 웹 관련 변경만 trigger; main 개발·APK·기타 실험 분기 자동 게시 안 함. 다른 브랜치의 웹 변경은 현재 운영 후보에 검토·통합해야 반영됨. 최종 통합/분기 변경은 별도 PO.
- `.github/workflows/hoja-domain-publish.yml`: 빌드 allowlist→12개 이상 단위/격리 Chromium 회귀→noindex 보존→검증 tar.gz artifact 1일+SHA256→별도 publish job→별도 공개 HTTPS audit. 기존 클래스 클라우드 금지 및 공식 설치 링크 유지. 기존 audit와 동일한 HTML beacon 예외만 적용. 동시 publish 방지. CI 실패면 게시 안 함.
- 새 환경 `hoja-production`에 branch restriction exact candidate/hoja-domain-20261224. Cloudflare Pages Edit 단일 account token(권한이 프로젝트 단위로 제한되지 않을 수 있음). 토큰은 환경 secret `HOJA_CF_PAGES_DEPLOY_TOKEN`에만 등록, 채팅·로그·코드 금지. DNS/Workers/청구 권한 금지. repo variable `HOJA_PAGES_AUTO_DEPLOY=true`로 활성화. 비어 있거나 false면 verified only; 필요 시 변수 false 즉시 설정 후 진행 중 실행 검토/취소. 최초 CI는 토큰 미등록/변수 미설정에서 HOLD.
- 기존 Pages rollback은 대시보드에서 이전 검증된 배포 선택. DNS 건들 필요 없음. Live audit 실패는 명시 FAIL 후 기존 배포 확인·rollback 판단, 자동 rollback 없음.
- 실제 최초 게시 및 검증은 별도 기록. 기존 운영 페이지가 유지될 때까지 승인된 자동 배포 설정만 변경.

## 최초 자동배포 결과 (2026-12-25 08:51 KST)

PO 승인 후 Pages Write 단일 계정 토큰 `HOJA Pages GitHub Actions deploy` 발급, 환경 `hoja-production`의 `HOJA_CF_PAGES_DEPLOY_TOKEN` 등록, `HOJA_PAGES_AUTO_DEPLOY=true` 활성화. [최종 CI 51689221988](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/51689221988), 소스 `2dab7c110ea1ed0bd0ec3e3881a217ff85a5ea36`: verify / publish / live-check 모두 SUCCESS. Cloudflare 실제 신규 배포 `https://155d7dcf.hoja-domain-preview.pages.dev` (284개 기존 동일 파일 재사용, `_headers` 게시); 공식 토큰 사용 기록 확인. 공개 HTTPS preview 17/17 raw exact, apex 17/17 (12 raw exact, 5 Cloudflare Insights 한 줄 제거 후 exact), noindex 전부, canonical 3/3, legacy GitHub HTTP 200, class-life cloud modules 4/4 미제공. 실제 OAuth 로그인/저장 및 보드/서버폰 실기 미검증. 기존 DNS/Workers/기존 GitHub Pages/Google/네이티브 배포 변경 없음.

실패 과정: 초기 토큰 ID 오등록으로 인증 실패, 회전 후 이전 토큰 인증 불가; 새 계정 토큰 발급 및 신규 환경 secret으로 성공. 이전 Cloudflare 토큰 삭제 확인(유효 배포 토큰 한 개). GitHub의 미사용 `HOJA_CF_PAGES_TOKEN`, `HOJA_CF_PAGES_ACCOUNT_TOKEN`은 삭제 UI 오류로 남았으나 이전 토큰 폐기되어 권한 없고 현재 workflow는 참조하지 않음. 추후 관리자가 정리 가능. 현재 토큰 실제 값은 문서/로그/코드 미기록.

주의: `main` 변경은 자동 반영되지 않으며 도메인 후보 브랜치에 웹 변경을 통합해야 자동 게시된다. 기존 main 개발(Claude)과 분리 유지. 게시 차단 시 변수 false; 이미 시작한 CI는 별도 취소/검토. noindex 정책 유지.
