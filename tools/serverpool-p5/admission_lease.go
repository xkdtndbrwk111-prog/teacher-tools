package main
import("time";"errors")
// Volatile, fail-closed admission lease; never restore permission from disk.
// Only the authenticated loopback controller can renew it. Existing result
// retrieval, ACK and receipt reconciliation are deliberately not fenced.
const admissionTTL=4*time.Second
func(m *Main) admissionAllowedLocked()bool{return !m.admissionRequired||!m.storageFault&&m.now().Before(m.admissionUntil)}
func(m *Main) admissionAllowed()bool{m.mu.RLock();defer m.mu.RUnlock();return m.admissionAllowedLocked()}
func(m *Main) setAdmission(renew bool)error{
 m.mu.Lock();defer m.mu.Unlock()
 if !m.admissionRequired{return errors.New("admission lease not enabled")}
 if !renew{m.admissionUntil=time.Time{};return nil}
 if m.storageFault{return errors.New("storage fault")}
 m.admissionUntil=m.now().Add(admissionTTL);return nil
}
