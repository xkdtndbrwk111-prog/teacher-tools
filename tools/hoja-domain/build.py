"""Build an isolated, local-only HOJA web candidate. Never uploads or deploys."""
import argparse
import hashlib
import json
import shutil
import subprocess
from pathlib import Path, PurePosixPath
from html.parser import HTMLParser
from urllib.parse import urlsplit, unquote

ROOT = Path(__file__).resolve().parents[2]
LEGACY = "https://xkdtndbrwk111-prog.github.io/teacher-tools/"
ROOT_FILES = {"index.html", "hub.css", "hub.js", "usage-stats.js", "launch-metrics-config.js"}
PREFIXES = ("assets/hub/", "shared/", "hanja/", "seating/", "hoja-board/", "classroom/host/", "classroom/shared/", "classroom/grades/")
SURVEY_FILES = {"classroom/survey/core.mjs", "classroom/survey/charm-recommendation.mjs", "classroom/survey/v0.2.md"}
EXCLUDED_FILES = {"hoja-board/release.json", "hanja/recover-20261006.html", "hanja/recovery-inspector-20261007.html", "classroom/host/life-cloud.mjs", "classroom/host/life-cloud-config.mjs"}
TYPES = {".html", ".css", ".js", ".mjs", ".json", ".svg", ".png", ".jpg", ".jpeg", ".webp", ".gif", ".ico", ".woff2", ".woff", ".ttf", ".mp4", ".webm", ".mp3", ".wav", ".ogg", ".wasm", ".avif", ".txt"}
BLOCK = {"test", "tests", "fixtures", "fixture", "node_modules", "private", "secrets", "backup", "backups", "docs", "dev", "tools", "cloud", "server"}
REQUIRED = {"index.html", "hub.js", "hub.css", "usage-stats.js", "hanja/index.html", "hanja/app.js", "seating/index.html", "seating/app.js", "shared/student-registry.js", "classroom/host/class-store.js", "classroom/host/life-mount.js", "classroom/host/life-public-url.mjs", "classroom/host/manager-home.js", "hoja-board/index.html", "classroom/grades/index.html", "classroom/grades/model.mjs", "classroom/grades/storage.mjs"} | SURVEY_FILES

def selected(name):
    p = PurePosixPath(name)
    if name in EXCLUDED_FILES or p.name.startswith(("recover-", "recovery-")):
        return False
    if name in SURVEY_FILES:
        return True
    if any(part.startswith(".") or part.lower() in BLOCK for part in p.parts):
        return False
    if any(word in p.name.lower() for word in (".test.", ".spec.", ".secret.", "credentials", "service-account", "package-lock", "firebase-admin")):
        return False
    return name in ROOT_FILES or (name.startswith(PREFIXES) and p.suffix.lower() in TYPES)

def once(text, old, new, n=1):
    if text.count(old) != n:
        raise ValueError(f"Installation source changed; review exact anchor {old!r}")
    return text.replace(old, new)

def install_overlay(text):
    # Only the candidate output is transformed. The original signed release page
    # and all stable files remain byte-for-byte unchanged in the repository.
    for channel in ("native-v2", "android-v1"):
        text = once(text, f"new URL('../stable/{channel}/',location.href)",
                    f"new URL('{LEGACY}stable/{channel}/')")
    text = once(text, "credentials:'same-origin'", "credentials:'omit'", 3)
    text = once(text, "{cache:'no-store',credentials:'omit'}", "{cache:'no-store',credentials:'omit',redirect:'error'}")
    text = once(text, "url.origin!==location.origin", "url.origin!==base.origin", 2)
    text = once(text, 'href="../stable/native-v1/', f'href="{LEGACY}stable/native-v1/')
    text = once(text, '<p class="lead">', f'<p class="info">설치 파일을 확인할 수 없는 경우 <a href="{LEGACY}hoja-board/" rel="noopener noreferrer">기존 공식 설치 페이지</a>에서 확인하세요.</p>\n<p class="lead">')
    return text

class Links(HTMLParser):
    def __init__(self):
        super().__init__()
        self.links = []
    def handle_starttag(self, tag, attrs):
        for key, val in attrs:
            if val and key in ("src", "href", "poster"):
                self.links.append(val)

def check_entries(output):
    for rel in ("index.html", "seating/index.html", "hanja/index.html", "hoja-board/index.html", "classroom/grades/index.html"):
        parser = Links()
        parser.feed((output / rel).read_text(encoding="utf-8"))
        for link in parser.links:
            u = urlsplit(link)
            if u.scheme or u.netloc or not u.path:
                continue
            target = (output / rel).parent / unquote(u.path)
            target = target.resolve()
            if not target.is_relative_to(output):
                raise ValueError(f"{rel}: link escapes candidate: {link}")
            if target.is_dir():
                target = target / "index.html"
            if not target.is_file():
                raise ValueError(f"{rel}: missing local link {link}")

def build(output):
    output = output.resolve()
    if output.is_relative_to(ROOT) or output.exists():
        raise ValueError("Output must be a fresh directory outside the checkout")
    tracked = subprocess.check_output(["git", "ls-files", "-z"], cwd=ROOT).decode().split("\0")
    names = sorted({n for n in tracked if n and selected(n)})
    missing = REQUIRED - set(names)
    if missing:
        raise ValueError(f"Required public files missing: {sorted(missing)}")
    if len(names) > 20000:
        raise ValueError("Review file count before any Pages deployment")
    for name in names:
        src = ROOT / name
        if src.is_symlink() or not src.is_file() or not src.resolve().is_relative_to(ROOT):
            raise ValueError(f"Not a regular tracked file: {name}")
        if src.stat().st_size > 25 * 1024 * 1024:
            raise ValueError(f"Review file over 25 MiB: {name}")
        with src.open("rb") as f:
            if f.read(48).startswith(b"version https://git-lfs.github.com/spec/v1"):
                raise ValueError(f"Unmaterialized LFS file: {name}")
    output.mkdir(parents=True)
    for name in names:
        dst = output / name
        dst.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(ROOT / name, dst)
    page = output / "hoja-board/index.html"
    page.write_text(install_overlay(page.read_text(encoding="utf-8")), encoding="utf-8")
    # New semester: remove only the built-in example roster in the mirror.
    # This never accesses or deletes browser data and never alters legacy source.
    seat = output / "seating/app.js"
    seat.write_text(once(seat.read_text(encoding="utf-8"), 'const DEFAULT_NAMES=["김민수","이서연","박준호","최유진","정하늘","윤지호","한서아","오도윤","강채원","임현우"];', "const DEFAULT_NAMES=[];"), encoding="utf-8")
    # Candidate only: disable class-life cloud at both the manager and shared
    # presentation boundary. Keep the legacy source and other Google integrations.
    shutil.copyfile(ROOT / "tools/hoja-domain/life-phone-pending.js",
                    output / "classroom/host/life-mount.js")
    (output / "classroom/host/life-public-url.mjs").write_text(
        "export function validatePublicSurveyUrl(){throw Error('서버폰 설문 QR 연동 준비 중');}\n",
        encoding="utf-8")
    manager = output / "classroom/host/manager-home.js"
    manager_source = once(manager.read_text(encoding="utf-8"),
        "설문 · 관찰 기록 · 분석", "서버폰 연동 준비 중")
    manager.write_text(once(manager_source,
        "자리배치·체육 모둠·학급생활 QR 발표는 각 메뉴의 학생 화면에서 실행할 수 있습니다.",
        "자리배치·체육 모둠 발표는 각 메뉴의 학생 화면에서 실행할 수 있습니다. 학급생활 QR은 서버폰 연동 후 지원합니다."),
        encoding="utf-8")
    # Refuse to publish any known class-life backend/project reference in web text.
    blocked = ("teacher-tools-class-life-397335421867", "tt-cloud-test-111-20261108",
               "life-cloud-config.mjs", "life-cloud.mjs")
    for path in output.rglob("*"):
        if path.is_file() and path.suffix in {".html", ".js", ".mjs", ".json", ".md", ".txt", ".css"}:
            raw = path.read_text(encoding="utf-8")
            if any(value in raw for value in blocked):
                raise ValueError(f"Class-life cloud reference in {path.relative_to(output)}")
    check_entries(output)
    # Inventory is written to stdout, not publicly served. No deployment command.
    inventory = [{"path": n, "bytes": (output / n).stat().st_size,
                  "sha256": hashlib.sha256((output / n).read_bytes()).hexdigest()} for n in names]
    print(json.dumps({"mode": "TEST_ONLY", "file_count": len(names), "files": inventory}, ensure_ascii=False))

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    build(parser.parse_args().output)
