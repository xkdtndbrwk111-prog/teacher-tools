# 교내 유선 LAN 진단 (격리 개발용)

호자보드 서비스·원장·학생 정보와 무관한 임시 실행 파일. 자동 탐색 가능 여부만 확인한다. 두 Windows PC에서 같은 임의 32바이트 키를 환경변수 HOJA_BOARDPOOL_TEST_KEY에 입력한다(값을 저장소/로그에 남기지 말 것). 각 PC의 실제 유선 IPv4를 ipconfig에서 확인한다. 관리자가 허용한 네트워크에서만 실행한다.

- PC A: hoja-boardpool-probe.exe -mode listen -bind A의IPv4 -label "test A"
- PC B: hoja-boardpool-probe.exe -mode scan -bind B의IPv4
- 자동 탐색이 막히면 B: hoja-boardpool-probe.exe -mode scan -bind B의IPv4 -target A의IPv4
- 반대로도 시험한다. 응답이 없으면 학교 정책/방화벽 담당자에게 확인. 방화벽을 끄지 않는다. Ctrl+C로 종료.

UDP 17491, HMAC 인증, 동일 서브넷 범위, 15초 시각 허용, nonce 및 제한된 응답 캐시. 자동 탐색은 directed broadcast를 시도한다. 이 진단은 임시 공유 키를 사용하는 것으로 운영 인증·상호 신뢰·암호화·대표권·메시지 전달 구현이 아니다. listen은 directed broadcast 수신을 위해 wildcard UDP 바인딩하되 선택한 서브넷 발신만 처리한다. 물리 인터페이스 격리 및 실제 Windows/학교 정책은 현장 검증 필요. 학교 PC 사이 직접 통신 불가 시 기존 Supabase 유지.
