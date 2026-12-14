# Minimal-mode teacher controls candidate — NOT RELEASE
Matched P5 hint fcd8034 and native strict nextAction. UI displays only the
last verified phase and one explicit action (setup / teacher ready / start
request), plus manual status refresh. Normal polls read broker cache;
no cloud request from those polls. A stale cloud action cannot become a USB
action because minimal-action is a separate pipe operation, accepted only
in cloud mode, only with cached room/action match and fresh authenticated
P5 hint. No command retry, no QR, scores, names, result, or open in cloud.
Start hint is NOT proof of student connectivity: P5 verifies actual
host/admission state; uncertain or denied command remains journaled until
reconciliation, and may require USB recovery. Previous P5 no hint means
read-only; older strict native clients cannot consume new hint, so pair
new pins only. Android probe APK 382233c unaffected; new private-mode APK
not yet built. No live cloud or physical test.