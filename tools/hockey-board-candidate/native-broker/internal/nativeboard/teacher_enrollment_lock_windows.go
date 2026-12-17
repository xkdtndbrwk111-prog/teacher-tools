//go:build windows

package nativeboard

import (
	"context"
	"strings"
)

// Private Windows composition: the caller supplies an independently trusted
// native setup provider and a native teacher confirmation. No launcher,
// WebView, CLI, screen reader or automatic trust decision is added here.
func runTeacherWindowsEnrollment(ctx context.Context, profile, code string, provider teacherSetupProvider, confirm func(context.Context,string,string) bool) teacherEnrollmentState {
	if confirm == nil { return teacherSetupRequired }
	return runTeacherWindowsLocked(ctx, profile, code, provider, func(ctx context.Context, q usbOnlyPairInput, boot string) teacherEnrollmentState {
		return pairTeacherWindows(ctx, profile, q, boot, confirm)
	})
}

// Lock the canonical, pre-existing candidate profile across setup, explicit
// confirmation, protected commit and marker finalization. LockProfile can
// create its target directory; reject missing/aliased profiles beforehand.
// Never acquire a second enrollment request for an occupied or previously
// reserved profile. The injected pair is private to native implementation
// and deterministic tests, not a selectable product transport.
func runTeacherWindowsLocked(ctx context.Context, profile, code string, provider teacherSetupProvider, pair teacherPreparedPair) teacherEnrollmentState {
	if ctx.Err() != nil { return teacherCancelled }
	if len(code)!=8 || strings.Trim(code,"0123456789")!="" || provider==nil || pair==nil || !teacherProfileDir(profile) {
		return teacherSetupRequired
	}
	release,err:=LockProfile(profile)
	if err!=nil { return teacherRecovery }
	defer release()
	if ctx.Err()!=nil { return teacherCancelled }
	if !teacherProfileFresh(profile) { return teacherRecovery }
	return runTeacherPreparedEnrollment(ctx,code,provider,pair)
}
