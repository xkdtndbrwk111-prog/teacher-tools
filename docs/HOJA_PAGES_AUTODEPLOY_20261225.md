# HOJA Pages 검증 후 자동 배포 — 2026-12-25

기존 Cloudflare Direct Upload 프로젝트 `hoja-domain-preview`의 production branch main(Cloudflare 측 이름)에만 검증된 정적 파일을 Wrangler로 업로드. 실제 GitHub main과 독립. DNS/Worker/NS/SSL/레거시 GitHub Pages/서명된 Windows·Android 배포/Google 설정은 변경하지 않는다.

- GitHub 소스 분기 `candidate/hoja-domain-20261224`에서 정적 웹 관련 변경만 trigger; main 개발·APK·기타 실험 분기 자동 게시 안 함. 다른 브랜치의 웹 변경은 현재 운영 후보에 검토·통합해야 반영됨. 최종 통합/분기 변경은 별도 PO.
- `.github/workflows/hoja-domain-publish.yml`: 빌드 allowlist→12개 이상 단위/격리 Chromium 회귀→noindex 보존→검증 tar.gz artifact 1일+SHA256→별도 publish job→별도 공개 HTTPS audit. 기존 클래스 클라우드 금지 및 공식 설치 링크 유지. 기존 audit와 동일한 HTML beacon 예외만 적용. 동시 publish 방지. CI 실패면 게시 안 함.
- 새 환경 `hoja-production`에 branch restriction exact candidate/hoja-domain-20261224. Cloudflare Pages Edit 단일 account token(권한이 프로젝트 단위로 제한되지 않을 수 있음). 토큰은 환경 secret `HOJA_CF_PAGES_TOKEN`에만 등록, 채팅·로그·코드 금지. DNS/Workers/청구 권한 금지. repo variable `HOJA_PAGES_AUTO_DEPLOY=true`로 활성화. 비어 있거나 false면 verified only; 필요 시 변수 false 즉시 설정 후 진행 중 실행 검토/취소. 최초 CI는 토큰 미등록/변수 미설정에서 HOLD.
- 기존 Pages rollback은 대시보드에서 이전 검증된 배포 선택. DNS 건들 필요 없음. Live audit 실패는 명시 FAIL 후 기존 배포 확인·rollback 판단, 자동 rollback 없음.
- 실제 최초 게시 및 검증은 별도 기록. 기존 운영 페이지가 유지될 때까지 승인된 자동 배포 설정만 변경.
