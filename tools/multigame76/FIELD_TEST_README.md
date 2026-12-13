# HOJA 1.66.76 field test kit — NOT RELEASE

This kit is a full isolated copy of the 1.66.75 native payload with a tested
multigame overlay. No production installer, no updater signing, no APK.
Do not copy its files into the installed HOJA Board directory.

## Start on test Windows PC
- Close any existing HOJA Board normally before using this test kit. It uses
  the same local port 17439. Do not kill unrelated programs.
- Extract to a normal user-writable directory. Do not run from inside ZIP.
- From a Windows PowerShell terminal in the extracted folder:
  `powershell -NoProfile -File .\Run-Isolated-Field.ps1`
- The script checks the complete payload inventory and copies it to a newly
  created, isolated test root under TEMP. No administrator access needed.
  It does not install or update HOJA Board. Keep the terminal open.
- Use the Windows tray's **멀티게임 메인 서버 연결** entry. Enter the real
  S25 private IP:port, certificate SHA-256 pin and one-time code.
- The separately provisioned S25 P5 and Flip5 game host must run the exact
  matching field candidates. Use synthetic seat names only.
- Stop through HOJA Board's tray **호자보드 완전 종료**; script then stops
  only the test-owned native local server. The isolated root is retained so
  technicians can inspect evidence. Its path is printed. Use the same
  isolated root only during the same field session; never merge its data into
  your classroom installation. Delete it manually after collecting evidence.

## Scope
Private individual Puzzle Bubble only, no public/team match yet. This is an
isolated technical test kit, not the production replacement or auto-update.
The real phone connection and physical QR scan still require field validation.
