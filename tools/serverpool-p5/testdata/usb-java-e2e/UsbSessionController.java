package kr.hoja.usbsession;

import java.util.Objects;
import java.util.UUID;

/**
 * Single-threaded foreground-service candidate. No Android APIs, I/O, network,
 * credentials, or real setting writes in this module. All input must be
 * serialized by the eventual trusted adapter, not exposed to remote clients.
 */
public final class UsbSessionController {
    public static final long ARM_MS = 90_000, ENABLE_MS = 8_000,
        AUTH_MS = 15_000, LEASE_MS = 15_000, DETACH_MS = 1_500,
        MAX_SESSION_MS = 90 * 60_000L;

    public enum Phase { IDLE, ARMED, ENABLING, WAIT_BOARD, ACTIVE, OFF_PENDING, RECOVERY }
    public enum Journal { CLEAN, PENDING, UNKNOWN }
    public enum Reason { NONE, ARM_EXPIRED, ALREADY_ON, ENABLE_FAILED, ENABLE_TIMEOUT,
        AUTH_TIMEOUT, AUTH_REJECTED, LEASE_EXPIRED, DETACHED, USER_STOP,
        SERVICE_STOP, PERMISSION_LOST, SESSION_EXPIRED, ADB_LOST, JOURNAL_FAILED,
        OFF_FAILED, RECOVERY_REQUIRED }
    public enum Source { AUTHENTICATED_USB_LOOPBACK, OTHER }

    // Request accepted != actual setting verified. Production implementation must
    // persist a recovery marker synchronously before any ON request.
    public interface Port {
        Journal readJournal();
        boolean markPending();
        boolean requestOn();
        boolean requestOff();
        boolean clearPending();
    }

    public record Identity(String p5, String board, String classroom, String boot) {
        public Identity {
            for (String value : new String[]{p5, board, classroom, boot}) {
                if (value == null || value.isBlank()) throw new IllegalArgumentException("empty identity");
            }
        }
    }
    public record Usb(boolean connected, boolean configured, boolean adbFunction) {
        public Usb {
            if (configured && !connected) throw new IllegalArgumentException("configured without data");
        }
    }
    // This event is NOT authentication; the future P5 adapter must construct it
    // only after verifying the existing TLS/pairing/identity/epoch contract and
    // binding it to the current attempt. Never accept values from a UI or JSON.
    public record Proof(UUID attempt, long sequence, Identity identity, Source source) {}

    private final Port port;
    private Phase phase;
    private Reason reason = Reason.NONE;
    private UUID attempt;
    private long lastProofSequence = -1;
    private long clock = -1, deadline = -1, hardDeadline = -1,
        detachSince = -1, leaseUntil = -1;
    private Usb usb;
    private Identity expected;
    private boolean owned, permission;

    public UsbSessionController(Port port) {
        this.port = Objects.requireNonNull(port);
        Journal journal;
        try { journal = port.readJournal(); } catch (RuntimeException e) { journal = Journal.UNKNOWN; }
        phase = journal == Journal.CLEAN ? Phase.IDLE : Phase.RECOVERY;
        if (phase == Phase.RECOVERY) reason = Reason.RECOVERY_REQUIRED;
    }
    public Phase phase() { return phase; }
    public Reason reason() { return reason; }
    public UUID attempt() { return attempt; }
    // Advisory only: does NOT grant write access or select a transport.
    // P5 fence/receipt and board failover remain independent and authoritative.
    public boolean usbEligible(long now) {
        advance(now);
        return phase == Phase.ACTIVE && permission && usb != null
            && usb.connected() && usb.configured() && usb.adbFunction();
    }

    private void advance(long now) {
        if (now < 0 || now < clock) throw new IllegalArgumentException("non-monotonic time");
        clock = now;
        if (phase == Phase.ARMED && now >= deadline) end(Reason.ARM_EXPIRED);
        if (!owned) return;
        if (now >= hardDeadline) { end(Reason.SESSION_EXPIRED); return; }
        if (detachSince >= 0 && now - detachSince >= DETACH_MS) { end(Reason.DETACHED); return; }
        if (phase == Phase.ENABLING && now >= deadline) { end(Reason.ENABLE_TIMEOUT); return; }
        if (phase == Phase.WAIT_BOARD && now >= deadline) { end(Reason.AUTH_TIMEOUT); return; }
        if (phase == Phase.ACTIVE && now >= leaseUntil) end(Reason.LEASE_EXPIRED);
    }
    public void tick(long now) { advance(now); }

    public void permission(long now, boolean granted) {
        advance(now);
        permission = granted;
        if (!granted && (owned || phase == Phase.ARMED)) end(Reason.PERMISSION_LOST);
    }

    // Only a fresh, explicit local user action after the human has verified
    // developer options OFF. No boot auto-arm or automatic retry after detach.
    public boolean arm(long now, Identity identity, boolean userApproved,
                       boolean manuallyVerifiedOff) {
        advance(now);
        if (phase != Phase.IDLE || !permission || !userApproved || !manuallyVerifiedOff
            || identity == null || usb == null || usb.connected() || usb.configured()
            || usb.adbFunction()) return false;
        expected = identity;
        attempt = UUID.randomUUID();
        lastProofSequence = -1;
        phase = Phase.ARMED;
        reason = Reason.NONE;
        deadline = now + ARM_MS;
        return true;
    }

    public void observe(long now, Usb snapshot) {
        Objects.requireNonNull(snapshot);
        advance(now);
        usb = snapshot;
        if (phase == Phase.ARMED && snapshot.connected() && snapshot.configured()) {
            if (!permission) { end(Reason.PERMISSION_LOST); return; }
            if (snapshot.adbFunction()) { end(Reason.ALREADY_ON); return; }
            // Treat a journal write failure/exception as uncertain; do not enable.
            if (!safe(port::markPending)) {
                phase = Phase.RECOVERY;
                reason = Reason.JOURNAL_FAILED;
                return;
            }
            owned = true;
            phase = Phase.ENABLING;
            deadline = now + ENABLE_MS;
            hardDeadline = now + MAX_SESSION_MS;
            if (!safe(port::requestOn)) end(Reason.ENABLE_FAILED);
            return;
        }
        if (!owned) return;
        // Even a short data/configuration loss invalidates the old transport
        // proof. Debounce only delays the OFF request, not the trust boundary.
        if (phase == Phase.ACTIVE && (!snapshot.connected() || !snapshot.configured())) {
            attempt = UUID.randomUUID();
            lastProofSequence = -1;
            phase = Phase.WAIT_BOARD;
            deadline = now + AUTH_MS;
        }
        if (!snapshot.connected() && !snapshot.configured()) {
            if (detachSince < 0) detachSince = now;
        } else {
            detachSince = -1;
        }
        if (phase == Phase.ENABLING && snapshot.adbFunction() && snapshot.connected()
                && snapshot.configured()) {
            phase = Phase.WAIT_BOARD;
            deadline = now + AUTH_MS;
        } else if ((phase == Phase.WAIT_BOARD || phase == Phase.ACTIVE)
                && snapshot.connected() && snapshot.configured() && !snapshot.adbFunction()) {
            end(Reason.ADB_LOST);
        }
    }

    // One local authenticated proof or heartbeat per lease; stale attempts
    // and unrelated transports cannot renew it. No credential material here.
    public boolean boardProof(long now, Proof proof) {
        return boardProof(now, proof, 0);
    }
    // Conservative observation age includes the local request round trip.
    public boolean boardProof(long now, Proof proof, long observedAgeMs) {
        advance(now);
        if (observedAgeMs < 0 || observedAgeMs >= LEASE_MS) return false;
        if (phase != Phase.WAIT_BOARD && phase != Phase.ACTIVE) return false;
        if (proof == null || proof.source() != Source.AUTHENTICATED_USB_LOOPBACK
            || !Objects.equals(proof.attempt(), attempt)
            || proof.sequence() <= lastProofSequence) return false;
        if (!expected.equals(proof.identity())) { end(Reason.AUTH_REJECTED); return false; }
        if (usb == null || !usb.connected() || !usb.configured() || !usb.adbFunction()) return false;
        lastProofSequence = proof.sequence();
        phase = Phase.ACTIVE;
        leaseUntil = now + LEASE_MS - observedAgeMs;
        return true;
    }
    public void boardRejected(long now, UUID id) {
        advance(now);
        if (owned && Objects.equals(id, attempt)) end(Reason.AUTH_REJECTED);
    }
    public void stop(long now) { advance(now); end(Reason.USER_STOP); }
    // UI onStop is not service shutdown. Actual service stop must call this;
    // process death/force-stop may not call it, hence the persistent journal.
    public void serviceStop(long now) { advance(now); end(Reason.SERVICE_STOP); }

    private interface Action { boolean run(); }
    private static boolean safe(Action action) {
        try { return action.run(); } catch (RuntimeException e) { return false; }
    }
    private void end(Reason why) {
        if (phase == Phase.OFF_PENDING || phase == Phase.RECOVERY || phase == Phase.IDLE) return;
        reason = why;
        if (!owned) { phase = Phase.IDLE; return; }
        owned = false;
        // Pending marker is intentionally retained after a successful write.
        phase = Phase.OFF_PENDING;
        if (!permission || !safe(port::requestOff)) {
            phase = Phase.RECOVERY;
            if (permission) reason = Reason.OFF_FAILED;
        }
    }
    // Explicit supervised recovery only. A missing adb extra is not global OFF.
    public boolean recoverOff(long now, boolean userApproved) {
        advance(now);
        if (phase != Phase.RECOVERY || !permission || !userApproved) return false;
        if (!safe(port::requestOff)) { reason = Reason.OFF_FAILED; return false; }
        phase = Phase.OFF_PENDING;
        return true;
    }
    public boolean confirmOff(long now, boolean manuallyVerifiedOff) {
        advance(now);
        if ((phase != Phase.OFF_PENDING && phase != Phase.RECOVERY)
            || !manuallyVerifiedOff || (usb != null && usb.adbFunction())) return false;
        if (!safe(port::clearPending)) {
            phase = Phase.RECOVERY;
            reason = Reason.JOURNAL_FAILED;
            return false;
        }
        phase = Phase.IDLE;
        expected = null;
        attempt = null;
        lastProofSequence = -1;
        detachSince = -1;
        deadline = -1;
        hardDeadline = -1;
        leaseUntil = -1;
        // Require a new observation before another explicit arm.
        usb = null;
        return true;
    }
}
