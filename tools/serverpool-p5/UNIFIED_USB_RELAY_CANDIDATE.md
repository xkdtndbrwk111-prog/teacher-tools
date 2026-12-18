# Unified USB/private relay candidate — NOT RELEASE

Single integration lineage based on GPT readiness 0aabf134 and Claude USB
standby 05a9eb3. Keep GPT private-realtime-v2 receiver (bounded pending ACK,
rate limits, boot-bound credentials, readiness gate). Import Claude's
authenticated USB activity and opt-in usbSilenceMs cold-start trigger.
No second receiver or competing config. Prior candidate branches are retained
for provenance only; do not package either as the integrated APK.

Canonical config: relay.mode=private-realtime-v2, credentialsFile=<absolute
owner-only boot-bound JSON file>, usbSilenceMs=<0 or 3000..600000>. Probe mode
retained. Credentials schema from PRIVATE_REALTIME_RECEIVER.md (hex key).
The silence trigger is off by default; proposed trial local USB health
interval 2s and lease 8s, not measured. No Supabase polling. A USB health
request may stop standby while USB is healthy; an active cloud fence keeps
receiver running until authenticated USB activation. Single-board trial only:
global lease is insufficient for multiple independent boards. Native automatic
health sender/controller and provisioned test credentials still required.
No production or live cloud changes. Android candidate still probe.
