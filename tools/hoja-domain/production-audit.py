import hashlib, os, re, sys
from pathlib import Path
from urllib.request import Request, build_opener, HTTPRedirectHandler
from urllib.error import HTTPError, URLError
from concurrent.futures import ThreadPoolExecutor
class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None
def request(url, method="GET", headers=None, read=False):
    req = Request(url, method=method, headers={"User-Agent": "HOJA-domain-read-only-audit/1", **(headers or {})})
    try:
        response = build_opener(NoRedirect()).open(req, timeout=15)
    except HTTPError as exc:
        response = exc
    with response:
        return response.code, response.headers, response.read(26*1024*1024) if read else b""
root = Path(sys.argv[1]).resolve()
origins = ("https://hoja-domain-preview.pages.dev", "https://hoja.kr")
files = ["index.html","hub.js","hub.css","seating/index.html","seating/app.js",
         "hanja/index.html","hanja/app.js","shared/student-registry.js",
         "hoja-board/index.html","classroom/host/class-store.js",
         "classroom/host/life-mount.js","classroom/host/life-public-url.mjs",
         "classroom/host/manager-home.js","classroom/survey/v0.2.md","classroom/grades/index.html",
         "classroom/grades/google-cloud.mjs","classroom/grades/google-config.mjs"]
lines = ["## Public site integrity", "", "| Origin | Path | HTTP | Raw SHA256 match | Only known CF beacon excluded | noindex |", "|---|---|---|---|---|---|"]
def check_file(pair):
    origin, rel = pair
    try:
        route = rel.removesuffix("index.html") if rel.endswith("index.html") else rel
        status, headers, body = request(origin+"/"+route, read=True)
        expected = (root/rel).read_bytes()
        same = hashlib.sha256(body).digest() == hashlib.sha256(expected).digest()
        beacon_only = False
        if not same and origin == "https://hoja.kr" and rel.endswith(".html"):
            # Permit only a single Cloudflare Insights beacon on its own line.
            # The entire remaining byte sequence must exactly match the built file.
            cleaned, count = re.subn(rb'(?m)^[ \t]*<script\b(?=[^<>\r\n]*\bsrc="https://static\.cloudflareinsights\.com/beacon\.min\.js(?:/[A-Za-z0-9]+)?")(?=[^<>\r\n]*\bdata-cf-beacon=)[^<>\r\n]*></script>[ \t]*\r?\n?', b"", body)
            beacon_only = count == 1 and cleaned == expected
        noindex = "noindex" in headers.get("X-Robots-Tag","").lower()
        return f"| {origin} | {rel} | {status} | {same} | {beacon_only} | {noindex} |", status==200 and (same or beacon_only) and noindex
    except (URLError, OSError) as exc:
        return f"| {origin} | {rel} | {type(exc).__name__} | False | False | False |", False
with ThreadPoolExecutor(max_workers=4) as pool:
    results = list(pool.map(check_file, [(origin, rel) for origin in origins for rel in files]))
lines.extend(row for row, _ in results)
passed = all(ok for _, ok in results)
lines.extend(["", "## Canonical redirects and old independent site"])
for source, expected in (("https://www.hoja.kr/hanja/?check=domain", "https://hoja.kr/hanja/?check=domain"),
                         ("http://hoja.kr/", "https://hoja.kr/"),
                         ("http://www.hoja.kr/", "https://hoja.kr/")):
    try:
        status, h, _ = request(source)
        loc = h.get("Location","")
        if source == "http://www.hoja.kr/" and status in (301,302,307,308) and loc == "https://www.hoja.kr/":
            status, h, _ = request(loc)
            loc = h.get("Location","")
        ok = status in (301,302,307,308) and loc == expected
        lines.append(f"- {source}: HTTP {status}; canonical redirect: {ok}")
        passed = passed and ok
    except (URLError, OSError) as exc:
        lines.append(f"- {source}: {type(exc).__name__}")
        passed = False
status, _, body = request("https://xkdtndbrwk111-prog.github.io/teacher-tools/", read=True)
old_ok = status == 200 and "호자 마을".encode() in body
lines.append(f"- Original GitHub Pages: HTTP {status}; legacy hub: {old_ok}")
passed = passed and old_ok
lines.extend(["", "## Class-life cloud code not published"])
for origin in origins:
    for rel in ("classroom/host/life-cloud.mjs","classroom/host/life-cloud-config.mjs"):
        status, headers, body = request(origin+"/"+rel, read=True)
        # Pages can serve an HTML fallback for a missing route; never accept JS.
        absent = status == 404 or (status == 200 and "text/html" in headers.get("Content-Type","").lower() and b"teacher-tools-class-life-397335421867" not in body and b"tt-cloud-test-111-20261108" not in body)
        lines.append(f"- {origin}/{rel}: HTTP {status}; no old module served: {absent}")
        passed = passed and absent
result = "\n".join(lines)
print(result)
with open(os.environ["GITHUB_STEP_SUMMARY"],"a",encoding="utf-8") as out:
    out.write(result+"\n")
if not passed:
    raise SystemExit("Public preview, canonical domain, or legacy route requires review")
