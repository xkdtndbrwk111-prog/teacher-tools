# Minimal control hint candidate — not release
Based on unified P5 382233c, new branch; existing probe APK pin unchanged.
Adds optional nextAction to sealed state, only setup/ready/start when
durable phase, teacher-ready, admission, live server/epoch and no pending
board receipt permit. It is not proof of student readiness: start must
still pass authoritative P5 host/student checks. No counts, names, scores,
roster, QR or extra host reads in projection. No background polling.
The new native client must match the fresh hint and only explicitly
requested teacher action; older P5 replies without the hint are read-only
in new UI. Older strict native clients reject the new optional field:
package only matched pins after CI. No production/physical/cloud changes.