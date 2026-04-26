//go:build fzf_debug
// +build fzf_debug

package fzf

import (
	"sync"

	"github.com/junegunn/fzf/src/util"
)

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

type defaultRecorder struct {
	mu     sync.Mutex
	events []DiagnosticEvent
}

func (r *defaultRecorder) Record(event DiagnosticEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
}

func (r *defaultRecorder) Events() []DiagnosticEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]DiagnosticEvent, len(r.events))
	copy(result, r.events)
	return result
}

func (r *defaultRecorder) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = nil
}

func (r *defaultRecorder) Close() {}

var globalDiagnosticRecorder DiagnosticRecorder = &defaultRecorder{}

func SetDiagnosticRecorder(recorder DiagnosticRecorder) {
	if recorder == nil {
		recorder = &defaultRecorder{}
	}
	globalDiagnosticRecorder = recorder
}

func GetDiagnosticRecorder() DiagnosticRecorder {
	return globalDiagnosticRecorder
}

func diagRecordSearchNew(query string, sort bool, hasCommand bool) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type:  DiagEvtSearchNew,
		Query: query,
		Sort:  sort,
		Details: map[string]any{
			"hasCommand": hasCommand,
		},
	})
}

func diagRecordReadNew(count int) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type: DiagEvtReadNew,
		Details: map[string]any{
			"count": count,
		},
	})
}

func diagRecordReadFin(success bool, failedCmd *string) {
	details := map[string]any{
		"success": success,
	}
	if failedCmd != nil {
		details["failedCommand"] = *failedCmd
	}
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type:    DiagEvtReadFin,
		Details: details,
	})
}

func diagRecordMatcherReset(query string, cancel bool, final bool, sort bool, rev revision) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type:     DiagEvtMatcherReset,
		Revision: rev,
		Query:    query,
		Final:    final,
		Cancel:   cancel,
		Sort:     sort,
	})
}

func diagRecordReqType(isReset bool, rev revision, final bool, sort bool) {
	evtType := DiagEvtReqRetry
	if isReset {
		evtType = DiagEvtReqReset
	}
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type:     evtType,
		Revision: rev,
		Final:    final,
		Sort:     sort,
	})
}

func diagRecordSearchProgress(progress float32) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type: DiagEvtSearchProgress,
		Details: map[string]any{
			"progress": progress,
		},
	})
}

func diagRecordSearchFin(cancelled bool, mergerLen int, final bool, rev revision) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type:     DiagEvtSearchFin,
		Revision: rev,
		Final:    final,
		Details: map[string]any{
			"cancelled":  cancelled,
			"mergerLen":  mergerLen,
		},
	})
}

func diagRecordReaderRestart(command string) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type: DiagEvtReaderRestart,
		Details: map[string]any{
			"command": command,
		},
	})
}

func diagRecordRevisionBumpMajor(oldRev, newRev revision) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type:     DiagEvtRevisionBumpMajor,
		Revision: newRev,
		Details: map[string]any{
			"oldRevision": oldRev,
		},
	})
}

func diagRecordRevisionBumpMinor(oldRev, newRev revision) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type:     DiagEvtRevisionBumpMinor,
		Revision: newRev,
		Details: map[string]any{
			"oldRevision": oldRev,
		},
	})
}

func diagRecordRevisionCheck(a, b revision, compatible bool) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type: DiagEvtRevisionCheck,
		Details: map[string]any{
			"revisionA":  a,
			"revisionB":  b,
			"compatible": compatible,
		},
	})
}

func diagRecordScanCancelled(rev revision) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type:     DiagEvtScanCancelled,
		Revision: rev,
	})
}

func diagRecordScanStarted(rev revision, final bool) {
	globalDiagnosticRecorder.Record(DiagnosticEvent{
		Type:     DiagEvtScanStarted,
		Revision: rev,
		Final:    final,
	})
}

func diagAttachEventBox(eb *util.EventBox) *util.EventBox {
	return eb
}
