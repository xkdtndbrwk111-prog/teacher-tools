package nativeboard

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// Candidate only: no pipe operation or launcher caller. The native caller
// must hold the existing exclusive profile lock, verify the selected ADB
// owner/device, and independently obtain the logical endpoint, TLS pin,
// expected class and P5 boot from the approved setup. Never take these from
// a WebView message or infer them from the presence of a USB device.
type teacherEnrollmentState string

const (
	teacherSetupRequired teacherEnrollmentState = "setup-required"
	teacherCancelled teacherEnrollmentState = "cancelled"
	teacherRecovery teacherEnrollmentState = "recovery-required"
	teacherRegistered teacherEnrollmentState = "registered"
)

// The marker contains no credentials. Retain it on every outcome after
// reservation, including restart, cancellation after request, and lost reply.
// An administrator must reconcile P5 and the local profile before clearing it.
// A fresh profile and its exclusive native lock are prerequisites.
func reserveTeacherEnrollment(profile string) bool {
	if !filepath.IsAbs(profile) || !strings.EqualFold(filepath.Base(profile), "usb-only-native-profile") {
		return false
	}
	canonical, err := filepath.EvalSymlinks(profile)
	if err != nil || filepath.Clean(canonical) != filepath.Clean(profile) {
		return false
	}
	for _, name := range []string{"board.dat", "usb.dat", "dual.dat", "intent.dat", "transition.dat", "p5-session.json"} {
		if _, err := os.Lstat(filepath.Join(profile, name)); !os.IsNotExist(err) {
			return false
		}
	}
	f, err := os.OpenFile(filepath.Join(profile, "teacher-enrollment-attempt"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return false
	}
	_, writeErr := f.WriteString("reserved\n")
	syncErr := f.Sync()
	closeErr := f.Close()
	// Even if a write fails, do not delete the marker or proceed.
	return writeErr == nil && syncErr == nil && closeErr == nil
}

// Readiness on restart must require an exact verified marker AND normal
// protected-profile / live identity checks. The existing legacy launcher
// does not consume this candidate marker; do not wire the candidate to it
// without also adding that startup gate.
func finishTeacherEnrollment(profile string) bool {
	path := filepath.Join(profile, "teacher-enrollment-attempt")
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != "reserved\n" {
		return false
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return false
	}
	_, writeErr := f.WriteString("verified\n")
	syncErr := f.Sync()
	closeErr := f.Close()
	return writeErr == nil && syncErr == nil && closeErr == nil
}

// The native confirmation dialog displays only board ID/class. The operator
// compares them on the phone, approves there, then explicitly confirms here.
// P5 independently enforces its own approval. No claim polling: the pinned
// P5 maps pending approval, binding conflict and storage error to HTTP 403,
// which cannot distinguish a safe retry from an uncertain mutation.
func teacherPairOnce(ctx context.Context, profile string, q usbOnlyPairInput, expectedBoot string, link boardLink, confirm func(context.Context, string, string) bool, commit usbOnlyCommit) teacherEnrollmentState {
	c := Credential{Endpoint: q.Endpoint, Pin: q.Pin, BoardID: q.BoardID}
	_, port, _ := net.SplitHostPort(q.Endpoint)
	if !validCredential(c, false) || port != "28864" || !validClassID(q.ClassID) ||
		len(q.Code) != 8 || strings.Trim(q.Code, "0123456789") != "" ||
		!validADBConfig(q.ADB) || !hexN(expectedBoot, 48) || link == nil || confirm == nil || commit == nil {
		return teacherSetupRequired
	}
	if ctx.Err() != nil {
		return teacherCancelled
	}
	client, err := newBoardLinkClient(c, link)
	if err != nil {
		return teacherSetupRequired
	}
	defer client.Close()
	if !reserveTeacherEnrollment(profile) {
		return teacherRecovery
	}
	window, cancel := context.WithTimeout(ctx, usbOnlyClaimWindow)
	defer cancel()
	req, err := client.RequestPair(window, q.Code)
	if err != nil {
		return teacherRecovery
	}
	if !confirm(window, q.BoardID, q.ClassID) || window.Err() != nil {
		return teacherRecovery
	}
	claimed, err := client.ClaimPair(window, req)
	if err != nil || claimed.BoardID != q.BoardID || claimed.ClassID != q.ClassID || claimed.Token == "" {
		return teacherRecovery
	}
	p := usbOnlyProfile{1, q.ADB.PID, q.ADB.Port, q.ADB.Path, q.ADB.Pin, q.ADB.Serial, claimed.BoardID, claimed.ClassID}
	if !p.valid(claimed) || commit(claimed, p) != nil {
		return teacherRecovery
	}
	// Save the claimed credential with the existing protected commit before
	// further use. A failure here is recovery, never a new enrollment.
	v, err := newBoardLinkClient(claimed, link)
	if err != nil {
		return teacherRecovery
	}
	defer v.Close()
	if _, err = v.Me(window); err != nil {
		return teacherRecovery
	}
	current, err := v.Current(window)
	if err != nil || current.P5Boot != expectedBoot {
		return teacherRecovery
	}
	// Registration is not operational readiness; the normal broker must
	// separately establish its transport fence and reconcile receipts.
	if !finishTeacherEnrollment(profile) {
		return teacherRecovery
	}
	return teacherRegistered
}
