package nativeboard

import (
	"context"
	"strings"
)

// The native setup provider is the trust boundary, not this shape. It must
// return an independently approved, coherent snapshot of the phone and
// the local ADB owner. Neither WebView data nor USB enumeration alone
// authenticates the phone. This type deliberately has no pairing code.
type teacherApprovedSetup struct {
	Endpoint string
	Pin      string
	BoardID  string
	ClassID  string
	Boot     string
	ADB      pairADB
}
type teacherSetupProvider func(context.Context) (teacherApprovedSetup, error)
type teacherPreparedPair func(context.Context, usbOnlyPairInput, string) teacherEnrollmentState

// A private orchestration boundary for the future native dialog adapter.
// A provider failure must not invoke pairing, and pairing is invoked at
// most once. The code is passed only into the pairing procedure, never
// into setup discovery. The provider and pair callback are native-only;
// the callback must hold the existing exclusive profile lock. The actual
// approved setup acquisition and launcher integration remain separate.
func runTeacherPreparedEnrollment(ctx context.Context, code string, provider teacherSetupProvider, pair teacherPreparedPair) teacherEnrollmentState {
	if ctx.Err() != nil { return teacherCancelled }
	if len(code) != 8 || strings.Trim(code, "0123456789") != "" || provider == nil || pair == nil {
		return teacherSetupRequired
	}
	setup, err := provider(ctx)
	if ctx.Err() != nil { return teacherCancelled }
	if err != nil { return teacherSetupRequired }
	q := usbOnlyPairInput{Endpoint: setup.Endpoint, Pin: setup.Pin, BoardID: setup.BoardID, ClassID: setup.ClassID, Code: code, ADB: setup.ADB}
	if !validTeacherPairInputs(q, setup.Boot) { return teacherSetupRequired }
	if ctx.Err() != nil { return teacherCancelled }
	return pair(ctx, q, setup.Boot)
}
