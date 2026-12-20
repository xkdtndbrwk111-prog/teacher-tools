package modefence_test

// Isolated cohort turnover stress: the existing durable reservation candidate
// is reused unchanged. Membership, receipts and authority callback are synthetic.
// No P5 mount, host dispatch, actual TTCoins, bot simulation, or performance test.
import (
    "errors"
    "fmt"
    "path/filepath"
    "sync"
    "sync/atomic"
    "testing"

    mf "hoja.local/game-center-student-auth-candidate/modefence"
)

// Each operation submits two concurrent copies. Only one may claim dispatch.
// All operations on disjoint seats should succeed simultaneously.
func cohortReservations(t *testing.T, f *mf.Fence, ops []mf.Request, wantFresh int32) {
    t.Helper()
    gate := make(chan struct{})
    var wg sync.WaitGroup
    var fresh atomic.Int32
    failures := make(chan error, 2*len(ops))
    for _, q := range ops {
        for retry := 0; retry < 2; retry++ {
            wg.Add(1)
            go func(q mf.Request) {
                defer wg.Done()
                <-gate
                a, e := f.Reserve(q)
                if e != nil {
                    failures <- fmt.Errorf("%s: %w", q.OperationID, e)
                } else if a.Fresh {
                    fresh.Add(1)
                }
            }(q)
        }
    }
    close(gate)
    wg.Wait()
    close(failures)
    for err := range failures {
        t.Error(err)
    }
    if t.Failed() {
        t.FailNow()
    }
    if fresh.Load() != wantFresh {
        t.Fatalf("fresh dispatch rights: got %d want %d", fresh.Load(), wantFresh)
    }
    // The pinned candidate exposes Reserve/Resolve only (no Find/read
    // routing API). Exact full-roster retries must remain read-only; a
    // different mode and an otherwise-unowned principal reusing a member's
    // attempt ID must both be refused by the existing durable fence.
    for _, q := range ops {
        reserve(t, f, q, false)
        changed := q
        if q.Mode == "teacher" {
            changed.Mode = "friends"
        } else {
            changed.Mode = "teacher"
        }
        blocked(t, f, changed)
        for _, m := range q.Members {
            reuse := request("attempt-reuse", "solo", 1000)
            reuse.Members[0].AttemptID = m.AttemptID
            blocked(t, f, reuse)
        }
    }
}

func TestIsolatedCohortMixedTurnover21And22(t *testing.T) {
    for _, humans := range []int{21, 22} {
        t.Run(fmt.Sprintf("humans-%d", humans), func(t *testing.T) {
            path := filepath.Join(t.TempDir(), "fence.json")
            f := open(t, path, true)

            // 7 or 8 solo students and 7 disjoint friend pairs cover the
            // entire human roster. Teacher match cannot interrupt any seat.
            solos := humans - 14
            var active []mf.Request
            var nums []int
            for seat := 1; seat <= humans; seat++ {
                nums = append(nums, seat)
                if seat <= solos {
                    active = append(active, request(fmt.Sprintf("solo-%d", seat), "solo", seat))
                } else if (seat-solos)%2 == 1 {
                    active = append(active, request(fmt.Sprintf("friends-%d", seat), "friends", seat, seat+1))
                }
            }
            teacher := request("teacher-full", "teacher", nums...)
            cohortReservations(t, f, active, int32(len(active)))
            blocked(t, f, teacher)
            // All seats have active ownership, including pupils in friend rooms.
            for _, seat := range nums {
                blocked(t, f, request(fmt.Sprintf("cross-solo-%d", seat), "solo", seat))
            }
            f.Close()
            f = open(t, path, false)
            cohortReservations(t, f, active, 0)
            blocked(t, f, teacher)
            t.Logf("COHORT_OWNERSHIP humans=%d solo=%d friends_rooms=7 fresh=%d retry_after_restart=0", humans, solos, len(active))

            // Hold the final friend pair on partial/unknown terminal evidence.
            // Other authorized operations can complete independently, but the
            // next teacher batch must wait for every original reservation.
            for _, q := range active[:len(active)-1] {
                resolve(t, f, q, "settled")
            }
            last := active[len(active)-1]
            incomplete := func(q mf.Request) (mf.Evidence, error) {
                e := evidence(q, "settled")
                e.Receipts = e.Receipts[:1]
                return e, nil
            }
            if err := f.Resolve(last, incomplete); !errors.Is(err, mf.ErrHold) {
                t.Fatalf("partial friend proof released ownership: %v", err)
            }
            blocked(t, f, teacher)
            for _, m := range last.Members {
                blocked(t, f, request("partial-block", "solo", seatNumber(t, m.Principal.StudentID)))
            }
            // Failed teacher batch has no partial reservation on released seat.
            nextSolo := request("unrelated-progress", "solo", 1)
            reserve(t, f, nextSolo, true)
            resolve(t, f, nextSolo, "not-charged")
            blocked(t, f, teacher)
            resolve(t, f, last, "refunded")

            cohortReservations(t, f, []mf.Request{teacher}, 1)
            for _, seat := range nums {
                blocked(t, f, request(fmt.Sprintf("teacher-block-solo-%d", seat), "solo", seat))
            }
            blocked(t, f, request("teacher-block-friends", "friends", 1, humans))
            f.Close()
            f = open(t, path, false)
            cohortReservations(t, f, []mf.Request{teacher}, 0)

            // 21-human teacher session has 21 receipt owners, not a synthetic
            // 22nd bot. (The actual game host controls bot admission.)
            variants := []func(mf.Request) (mf.Evidence, error){
                func(q mf.Request) (mf.Evidence, error) {
                    e := evidence(q, "free")
                    e.Receipts = e.Receipts[:len(e.Receipts)-1]
                    return e, nil
                },
                func(q mf.Request) (mf.Evidence, error) {
                    e := evidence(q, "free")
                    bot := e.Receipts[0]
                    bot.Principal.StudentID = "bot-not-student"
                    bot.AttemptID = "bot-attempt"
                    bot.ReceiptID = "bot-receipt"
                    e.Receipts = append(e.Receipts, bot)
                    return e, nil
                },
                func(q mf.Request) (mf.Evidence, error) {
                    return evidence(q, "settled"), nil // teacher must be free/not charged
                },
            }
            for _, invalid := range variants {
                if err := f.Resolve(teacher, invalid); !errors.Is(err, mf.ErrHold) {
                    t.Fatalf("invalid teacher proof released ownership: %v", err)
                }
                blocked(t, f, request("teacher-invalid-block", "solo", humans))
            }
            resolve(t, f, teacher, "free")
            // Terminal retry must never dispatch the teacher match again.
            if _, err := f.Reserve(teacher); !errors.Is(err, mf.ErrClosed) {
                t.Fatalf("terminal teacher reopened: %v", err)
            }
            f.Close()
            f = open(t, path, false)
            if _, err := f.Reserve(teacher); !errors.Is(err, mf.ErrClosed) {
                t.Fatalf("teacher reopened after restart: %v", err)
            }
            var verifierCalled bool
            if err := f.Resolve(teacher, func(mf.Request) (mf.Evidence, error) {
                verifierCalled = true
                return mf.Evidence{}, errors.New("terminal retry must not reverify")
            }); err != nil || verifierCalled {
                t.Fatalf("durable terminal retry reverified: %v called=%v", err, verifierCalled)
            }
            for _, m := range teacher.Members {
                reuse := request("terminal-attempt-reuse", "solo", 1000)
                reuse.Members[0].AttemptID = m.AttemptID
                blocked(t, f, reuse)
            }

            var finalSolo []mf.Request
            for _, seat := range nums {
                finalSolo = append(finalSolo, request(fmt.Sprintf("after-teacher-%d", seat), "solo", seat))
            }
            cohortReservations(t, f, finalSolo, int32(humans))
            for _, q := range finalSolo {
                resolve(t, f, q, "not-charged")
            }
            f.Close()
            f = open(t, path, false)
            for _, q := range append(append([]mf.Request(nil), active...), finalSolo...) {
                if _, err := f.Reserve(q); !errors.Is(err, mf.ErrClosed) {
                    t.Fatalf("old operation %s gained dispatch: %v", q.OperationID, err)
                }
            }
            t.Logf("COHORT_TURNOVER humans=%d teacher_receipts=%d synthetic_bot_receipt_rejected=true next_solo=%d", humans, len(teacher.Members), len(finalSolo))
        })
    }
}

func seatNumber(t *testing.T, id string) int {
    t.Helper()
    var n int
    if _, err := fmt.Sscanf(id, "student%d", &n); err != nil || n < 1 {
        t.Fatalf("invalid synthetic id %q", id)
    }
    return n
}
