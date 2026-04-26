//go:build !fzf_debug
// +build !fzf_debug

package fzf

import "github.com/junegunn/fzf/src/util"

type DiagnosticEventType int

const (
	DiagEvtSearchNew DiagnosticEventType = iota
	DiagEvtReadNew
	DiagEvtReadFin
	DiagEvtMatcherReset
	DiagEvtReqReset
	DiagEvtReqRetry
	DiagEvtSearchProgress
	DiagEvtSearchFin
	DiagEvtReaderRestart
	DiagEvtRevisionBumpMajor
	DiagEvtRevisionBumpMinor
	DiagEvtRevisionCheck
	DiagEvtScanCancelled
	DiagEvtScanStarted
)

func (t DiagnosticEventType) String() string {
	switch t {
	case DiagEvtSearchNew:
		return "SearchNew"
	case DiagEvtReadNew:
		return "ReadNew"
	case DiagEvtReadFin:
		return "ReadFin"
	case DiagEvtMatcherReset:
		return "MatcherReset"
	case DiagEvtReqReset:
		return "ReqReset"
	case DiagEvtReqRetry:
		return "ReqRetry"
	case DiagEvtSearchProgress:
		return "SearchProgress"
	case DiagEvtSearchFin:
		return "SearchFin"
	case DiagEvtReaderRestart:
		return "ReaderRestart"
	case DiagEvtRevisionBumpMajor:
		return "RevisionBumpMajor"
	case DiagEvtRevisionBumpMinor:
		return "RevisionBumpMinor"
	case DiagEvtRevisionCheck:
		return "RevisionCheck"
	case DiagEvtScanCancelled:
		return "ScanCancelled"
	case DiagEvtScanStarted:
		return "ScanStarted"
	default:
		return "Unknown"
	}
}

type DiagnosticEvent struct {
	Type     DiagnosticEventType
	Revision revision
	Query    string
	Final    bool
	Cancel   bool
	Sort     bool
	Details  map[string]any
}

type DiagnosticRecorder interface {
	Record(event DiagnosticEvent)
	Events() []DiagnosticEvent
	Clear()
	Close()
}

type noopRecorder struct{}

func (n *noopRecorder) Record(_ DiagnosticEvent)        {}
func (n *noopRecorder) Events() []DiagnosticEvent       { return nil }
func (n *noopRecorder) Clear()                           {}
func (n *noopRecorder) Close()                           {}

var globalDiagnosticRecorder DiagnosticRecorder = &noopRecorder{}

func SetDiagnosticRecorder(recorder DiagnosticRecorder) {
	globalDiagnosticRecorder = recorder
}

func GetDiagnosticRecorder() DiagnosticRecorder {
	return globalDiagnosticRecorder
}

func diagRecordSearchNew(query string, sort bool, hasCommand bool) {}
func diagRecordReadNew(count int) {}
func diagRecordReadFin(success bool, failedCmd *string) {}
func diagRecordMatcherReset(query string, cancel bool, final bool, sort bool, rev revision) {}
func diagRecordReqType(isReset bool, rev revision, final bool, sort bool) {}
func diagRecordSearchProgress(progress float32) {}
func diagRecordSearchFin(cancelled bool, mergerLen int, final bool, rev revision) {}
func diagRecordReaderRestart(command string) {}
func diagRecordRevisionBumpMajor(oldRev, newRev revision) {}
func diagRecordRevisionBumpMinor(oldRev, newRev revision) {}
func diagRecordRevisionCheck(a, b revision, compatible bool) {}
func diagRecordScanCancelled(rev revision) {}
func diagRecordScanStarted(rev revision, final bool) {}
func diagAttachEventBox(eb *util.EventBox) *util.EventBox { return eb }
