package nativeboard

import (
	"context"
	"io"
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
const teacherProfileName = "teacher-usb-native-profile"
const teacherMarkerName = "teacher-enrollment-attempt"
const teacherSealName = "teacher-enrollment.dat"

func teacherProfileDir(profile string) bool {
	if !filepath.IsAbs(profile) || !strings.EqualFold(filepath.Base(profile), teacherProfileName) {
		return false
	}
	canonical, err := filepath.EvalSymlinks(profile)
	return err == nil && strings.EqualFold(filepath.Clean(canonical), filepath.Clean(profile))
}

// Legacy modes must never adopt teacher-candidate profiles, including
// incomplete enrollment. The name check covers a missing/deleted marker.
func teacherProfileReserved(profile string) bool {
	if strings.EqualFold(filepath.Base(profile), teacherProfileName) {
		return true
	}
	if canonical, err := filepath.EvalSymlinks(profile); err == nil && strings.EqualFold(filepath.Base(canonical), teacherProfileName) {
		return true
	}
	for _, name := range []string{teacherMarkerName, teacherSealName} {
		if _, err := os.Lstat(filepath.Join(profile, name)); !os.IsNotExist(err) {
			return true
		}
	}
	return false
}

func teacherMarker(profile string) string {
	path := filepath.Join(profile, teacherMarkerName)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 32 {
		return ""
	}
	f, err := os.Open(path)
	if err != nil { return "" }
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 33))
	if err != nil { return "" }
	return string(raw)
}

func teacherProfileFresh(profile string) bool {
	if !teacherProfileDir(profile) {
		return false
	}
	for _, name := range []string{"board.dat", "usb.dat", "dual.dat", "intent.dat", "transition.dat", "p5-session.json", teacherSealName, teacherMarkerName} {
		if _, err := os.Lstat(filepath.Join(profile, name)); !os.IsNotExist(err) {
			return false
		}
	}
	return true
}

func reserveTeacherEnrollment(profile string) bool {
	if !teacherProfileFresh(profile) {return false}
	f, err := os.OpenFile(filepath.Join(profile, teacherMarkerName), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
	path := filepath.Join(profile, teacherMarkerName)
	if teacherMarker(profile) != "reserved\n" {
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
func validTeacherPairInputs(q usbOnlyPairInput, expectedBoot string) bool {
	c := Credential{Endpoint: q.Endpoint, Pin: q.Pin, BoardID: q.BoardID}
	_, port, _ := net.SplitHostPort(q.Endpoint)
	return validCredential(c,false) && port=="28864" && validClassID(q.ClassID) &&
		len(q.Code)==8 && strings.Trim(q.Code,"0123456789")=="" && validADBConfig(q.ADB) && hexN(expectedBoot,48)
}

func teacherPairOnce(ctx context.Context, profile string, q usbOnlyPairInput, expectedBoot string, link boardLink, confirm func(context.Context, string, string) bool, commit usbOnlyCommit, seal func(Credential, usbOnlyProfile, string) error) teacherEnrollmentState {
	c := Credential{Endpoint: q.Endpoint, Pin: q.Pin, BoardID: q.BoardID}
	if !validTeacherPairInputs(q,expectedBoot) || link == nil || confirm == nil || commit == nil || seal == nil {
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
	if seal(claimed, p, expectedBoot) != nil || !finishTeacherEnrollment(profile) {
		return teacherRecovery
	}
	return teacherRegistered
}

// The legacy USB-only route passes an empty expected boot. The teacher
// candidate must prove its enrolled boot; a phone restart requires a
// separate approved recovery rather than automatic re-enrollment.
func teacherStartupHealth(h usbHealth, expectedBoot string) usbHealth {
	if expectedBoot != "" && h.kind == usbAvailable && h.state.Boot != expectedBoot {
		return usbHealth{kind: usbUnverified}
	}
	return h
}
