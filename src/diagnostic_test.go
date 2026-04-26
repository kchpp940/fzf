//go:build fzf_debug
// +build fzf_debug

package fzf

import (
	"sync"
	"testing"
	"time"

	"github.com/junegunn/fzf/src/algo"
	"github.com/junegunn/fzf/src/util"
)

type testRecorder struct {
	mu     sync.Mutex
	events []DiagnosticEvent
}

func (r *testRecorder) Record(event DiagnosticEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
}

func (r *testRecorder) Events() []DiagnosticEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]DiagnosticEvent, len(r.events))
	copy(result, r.events)
	return result
}

func (r *testRecorder) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = nil
}

func (r *testRecorder) Close() {}

func (r *testRecorder) findEvents(typ DiagnosticEventType) []DiagnosticEvent {
	var result []DiagnosticEvent
	for _, e := range r.Events() {
		if e.Type == typ {
			result = append(result, e)
		}
	}
	return result
}

func (r *testRecorder) hasEvent(typ DiagnosticEventType) bool {
	return len(r.findEvents(typ)) > 0
}

func (r *testRecorder) eventCount(typ DiagnosticEventType) int {
	return len(r.findEvents(typ))
}

func setupTestRecorder(t *testing.T) *testRecorder {
	recorder := &testRecorder{}
	SetDiagnosticRecorder(recorder)
	t.Cleanup(func() {
		SetDiagnosticRecorder(nil)
	})
	return recorder
}

func simplePatternBuilder(cache *ChunkCache) func([]rune) *Pattern {
	return func(runes []rune) *Pattern {
		return BuildPattern(cache, make(map[string]*Pattern),
			true, algo.FuzzyMatchV2, true, CaseSmart, true, true, false,
			true, nil, Delimiter{}, revision{}, runes, make(map[int32]struct{}), 0)
	}
}

type testScheduler struct {
	cache           *ChunkCache
	chunkList       *ChunkList
	inputRevision   revision
	snapshotRevision revision
	snapshot        []*Chunk
	query           []rune
	sort            bool
}

func newTestScheduler() *testScheduler {
	cache := NewChunkCache()
	cl := NewChunkList(cache, func(item *Item, s []byte) bool {
		item.text = util.ToChars(s)
		return true
	})
	return &testScheduler{
		cache:           cache,
		chunkList:       cl,
		inputRevision:   revision{major: 1, minor: 0},
		snapshotRevision: revision{major: 1, minor: 0},
		query:           []rune{},
		sort:            true,
	}
}

func (s *testScheduler) addItems(items ...string) {
	for _, item := range items {
		s.chunkList.Push([]byte(item))
	}
	s.updateSnapshot()
}

func (s *testScheduler) updateSnapshot() {
	var changed bool
	s.snapshot, _, changed = s.chunkList.Snapshot(0)
	if changed {
		s.inputRevision.bumpMinor()
	}
	s.snapshotRevision = s.inputRevision
}

func (s *testScheduler) handleEvtReadNew() {
	reading := true
	final := !reading
	
	if !s.snapshotRevision.compatible(s.inputRevision) {
		s.query = []rune{}
	}
	s.updateSnapshot()
	
	diagRecordMatcherReset(string(s.query), false, final, s.sort, s.snapshotRevision)
}

func (s *testScheduler) handleEvtReadFin() {
	reading := false
	final := !reading
	
	if !s.snapshotRevision.compatible(s.inputRevision) {
		s.query = []rune{}
	}
	s.updateSnapshot()
	
	diagRecordMatcherReset(string(s.query), false, final, s.sort, s.snapshotRevision)
}

func (s *testScheduler) handleEvtSearchNew(query []rune, reading bool) {
	s.query = query
	final := !reading
	
	diagRecordSearchNew(string(query), s.sort, false)
	diagRecordMatcherReset(string(query), true, final, s.sort, s.snapshotRevision)
}

func (s *testScheduler) handleReload(command string) {
	s.inputRevision.bumpMajor()
	s.snapshotRevision = s.inputRevision
	
	diagRecordReaderRestart(command)
}

func TestDiagnostic_RevisionBumpMajor(t *testing.T) {
	recorder := setupTestRecorder(t)

	rev := revision{major: 1, minor: 5}
	oldRevValue := rev

	recorder.Clear()
	rev.bumpMajor()

	if !recorder.hasEvent(DiagEvtRevisionBumpMajor) {
		t.Error("Expected RevisionBumpMajor event")
	}

	bumpEvents := recorder.findEvents(DiagEvtRevisionBumpMajor)
	if len(bumpEvents) != 1 {
		t.Errorf("Expected 1 RevisionBumpMajor event, got %d", len(bumpEvents))
	} else {
		evt := bumpEvents[0]
		if evt.Revision.major != 2 || evt.Revision.minor != 0 {
			t.Errorf("Expected new revision {2, 0}, got {%d, %d}", evt.Revision.major, evt.Revision.minor)
		}
		oldRevFromDetails, ok := evt.Details["oldRevision"].(revision)
		if !ok {
			t.Error("Expected oldRevision in Details")
		} else if oldRevFromDetails.major != oldRevValue.major || oldRevFromDetails.minor != oldRevValue.minor {
			t.Errorf("Expected old revision {%d, %d}, got {%d, %d}",
				oldRevValue.major, oldRevValue.minor, oldRevFromDetails.major, oldRevFromDetails.minor)
		}
	}
}

func TestDiagnostic_RevisionBumpMinor(t *testing.T) {
	recorder := setupTestRecorder(t)

	rev := revision{major: 1, minor: 5}

	recorder.Clear()
	rev.bumpMinor()

	if !recorder.hasEvent(DiagEvtRevisionBumpMinor) {
		t.Error("Expected RevisionBumpMinor event")
	}

	bumpEvents := recorder.findEvents(DiagEvtRevisionBumpMinor)
	if len(bumpEvents) != 1 {
		t.Errorf("Expected 1 RevisionBumpMinor event, got %d", len(bumpEvents))
	} else {
		evt := bumpEvents[0]
		if evt.Revision.major != 1 || evt.Revision.minor != 6 {
			t.Errorf("Expected new revision {1, 6}, got {%d, %d}", evt.Revision.major, evt.Revision.minor)
		}
	}
}

func TestDiagnostic_RevisionCompatible(t *testing.T) {
	recorder := setupTestRecorder(t)

	rev1 := revision{major: 1, minor: 0}
	rev2 := revision{major: 1, minor: 5}
	rev3 := revision{major: 2, minor: 0}

	recorder.Clear()
	compatible1 := rev1.compatible(rev2)

	if !compatible1 {
		t.Error("Expected rev1 and rev2 to be compatible")
	}
	if !recorder.hasEvent(DiagEvtRevisionCheck) {
		t.Error("Expected RevisionCheck event")
	}

	checkEvents := recorder.findEvents(DiagEvtRevisionCheck)
	if len(checkEvents) != 1 {
		t.Errorf("Expected 1 RevisionCheck event, got %d", len(checkEvents))
	} else {
		evt := checkEvents[0]
		compatible, ok := evt.Details["compatible"].(bool)
		if !ok || !compatible {
			t.Error("Expected compatible=true")
		}
	}

	recorder.Clear()
	compatible2 := rev1.compatible(rev3)

	if compatible2 {
		t.Error("Expected rev1 and rev3 to be incompatible")
	}

	checkEvents2 := recorder.findEvents(DiagEvtRevisionCheck)
	if len(checkEvents2) != 1 {
		t.Errorf("Expected 1 RevisionCheck event, got %d", len(checkEvents2))
	} else {
		evt := checkEvents2[0]
		compatible, ok := evt.Details["compatible"].(bool)
		if !ok || compatible {
			t.Error("Expected compatible=false")
		}
	}
}

func TestDiagnostic_ReqType(t *testing.T) {
	recorder := setupTestRecorder(t)
	sortCriteria = []criterion{byScore, byLength}

	cache := NewChunkCache()
	cl := NewChunkList(cache, func(item *Item, s []byte) bool {
		item.text = util.ToChars(s)
		return true
	})

	cl.Push([]byte("test1"))
	cl.Push([]byte("test2"))

	snapshot, _, _ := cl.Snapshot(0)

	eb := util.NewEventBox()
	patternBuilder := simplePatternBuilder(cache)

	matcher := NewMatcher(cache, patternBuilder, true, false, eb, revision{}, 1)

	go matcher.Loop()
	defer matcher.Stop()

	recorder.Clear()
	matcher.Reset(snapshot, []rune("t"), false, false, true, revision{major: 0, minor: 0})
	time.Sleep(50 * time.Millisecond)

	if !recorder.hasEvent(DiagEvtReqRetry) {
		t.Error("Expected ReqRetry event when cancel=false")
	}
	if recorder.hasEvent(DiagEvtReqReset) {
		t.Error("Did not expect ReqReset event when cancel=false")
	}

	recorder.Clear()
	matcher.Reset(snapshot, []rune("te"), true, false, true, revision{major: 0, minor: 1})
	time.Sleep(50 * time.Millisecond)

	if !recorder.hasEvent(DiagEvtReqReset) {
		t.Error("Expected ReqReset event when cancel=true")
	}
}

func TestDiagnostic_ScanEvents(t *testing.T) {
	recorder := setupTestRecorder(t)
	sortCriteria = []criterion{byScore, byLength}

	cache := NewChunkCache()
	cl := NewChunkList(cache, func(item *Item, s []byte) bool {
		item.text = util.ToChars(s)
		return true
	})

	for i := 0; i < 50; i++ {
		cl.Push([]byte(string(rune('a' + (i % 26)))))
	}

	snapshot, _, _ := cl.Snapshot(0)

	eb := util.NewEventBox()
	patternBuilder := simplePatternBuilder(cache)

	matcher := NewMatcher(cache, patternBuilder, true, false, eb, revision{}, 1)

	recorder.Clear()
	go matcher.Loop()
	defer matcher.Stop()

	matcher.Reset(snapshot, []rune("a"), true, true, true, revision{major: 0, minor: 0})

	time.Sleep(200 * time.Millisecond)

	if !recorder.hasEvent(DiagEvtReqReset) {
		t.Error("Expected ReqReset event")
	}
	if !recorder.hasEvent(DiagEvtScanStarted) {
		t.Error("Expected ScanStarted event")
	}
	if !recorder.hasEvent(DiagEvtSearchFin) {
		t.Error("Expected SearchFin event")
	}

	events := recorder.Events()
	var (
		reqResetIdx    = -1
		scanStartedIdx = -1
		searchFinIdx   = -1
	)
	for i, evt := range events {
		switch evt.Type {
		case DiagEvtReqReset:
			reqResetIdx = i
		case DiagEvtScanStarted:
			scanStartedIdx = i
		case DiagEvtSearchFin:
			searchFinIdx = i
		}
	}

	if reqResetIdx < 0 || scanStartedIdx < 0 || searchFinIdx < 0 {
		t.Fatal("Missing required events")
	}

	if reqResetIdx > scanStartedIdx {
		t.Error("ReqReset should come before ScanStarted")
	}
	if scanStartedIdx > searchFinIdx {
		t.Error("ScanStarted should come before SearchFin")
	}

	searchFinEvents := recorder.findEvents(DiagEvtSearchFin)
	if len(searchFinEvents) > 0 {
		evt := searchFinEvents[0]
		if evt.Details == nil {
			t.Error("Expected Details in SearchFin event")
		} else {
			cancelled, ok := evt.Details["cancelled"].(bool)
			if ok && cancelled {
				t.Error("Expected cancelled=false")
			}
		}
	}
}

func TestDiagnostic_EventTypeString(t *testing.T) {
	tests := []struct {
		evt      DiagnosticEventType
		expected string
	}{
		{DiagEvtSearchNew, "SearchNew"},
		{DiagEvtReadNew, "ReadNew"},
		{DiagEvtReadFin, "ReadFin"},
		{DiagEvtMatcherReset, "MatcherReset"},
		{DiagEvtReqReset, "ReqReset"},
		{DiagEvtReqRetry, "ReqRetry"},
		{DiagEvtSearchProgress, "SearchProgress"},
		{DiagEvtSearchFin, "SearchFin"},
		{DiagEvtReaderRestart, "ReaderRestart"},
		{DiagEvtRevisionBumpMajor, "RevisionBumpMajor"},
		{DiagEvtRevisionBumpMinor, "RevisionBumpMinor"},
		{DiagEvtRevisionCheck, "RevisionCheck"},
		{DiagEvtScanCancelled, "ScanCancelled"},
		{DiagEvtScanStarted, "ScanStarted"},
		{DiagnosticEventType(999), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.evt.String(); got != tt.expected {
			t.Errorf("DiagnosticEventType(%d).String() = %q, want %q", tt.evt, got, tt.expected)
		}
	}
}

// ============================================================================
// 端到端调度决策测试 - 模拟 core 中的真实决策逻辑
// ============================================================================

func TestScheduler_EvtReadNew_Decision(t *testing.T) {
	recorder := setupTestRecorder(t)
	s := newTestScheduler()
	s.addItems("apple", "apricot", "banana")

	recorder.Clear()
	s.handleEvtReadNew()

	events := recorder.Events()

	t.Logf("Events for EvtReadNew (reading=true):")
	for i, e := range events {
		t.Logf("  [%d] %s", i, e.Type.String())
	}

	matcherResetEvents := recorder.findEvents(DiagEvtMatcherReset)
	if len(matcherResetEvents) != 1 {
		t.Fatalf("Expected 1 MatcherReset event, got %d", len(matcherResetEvents))
	}

	evt := matcherResetEvents[0]
	if evt.Cancel {
		t.Error("Expected cancel=false for EvtReadNew")
	}
	if evt.Final {
		t.Error("Expected final=false for EvtReadNew (reading=true)")
	}
	if !evt.Sort {
		t.Error("Expected sort=true")
	}
	if evt.Revision.major != 1 {
		t.Errorf("Expected revision.major=1, got %d", evt.Revision.major)
	}

	t.Log("✓ EvtReadNew decision verified: cancel=false, final=false, revision correctly passed")
}

func TestScheduler_EvtReadFin_Decision(t *testing.T) {
	recorder := setupTestRecorder(t)
	s := newTestScheduler()
	s.addItems("apple", "apricot", "banana")

	recorder.Clear()
	s.handleEvtReadFin()

	events := recorder.Events()

	t.Logf("Events for EvtReadFin (reading=false):")
	for i, e := range events {
		t.Logf("  [%d] %s", i, e.Type.String())
	}

	matcherResetEvents := recorder.findEvents(DiagEvtMatcherReset)
	if len(matcherResetEvents) != 1 {
		t.Fatalf("Expected 1 MatcherReset event, got %d", len(matcherResetEvents))
	}

	evt := matcherResetEvents[0]
	if evt.Cancel {
		t.Error("Expected cancel=false for EvtReadFin")
	}
	if !evt.Final {
		t.Error("Expected final=true for EvtReadFin (reading=false)")
	}
	if !evt.Sort {
		t.Error("Expected sort=true")
	}

	t.Log("✓ EvtReadFin decision verified: cancel=false, final=true")
}

func TestScheduler_EvtSearchNew_Decision(t *testing.T) {
	recorder := setupTestRecorder(t)
	s := newTestScheduler()
	s.addItems("apple", "apricot", "banana")

	recorder.Clear()
	s.handleEvtSearchNew([]rune("a"), true)

	events := recorder.Events()

	t.Logf("Events for EvtSearchNew (reading=true):")
	for i, e := range events {
		t.Logf("  [%d] %s", i, e.Type.String())
	}

	searchNewEvents := recorder.findEvents(DiagEvtSearchNew)
	if len(searchNewEvents) != 1 {
		t.Fatalf("Expected 1 SearchNew event, got %d", len(searchNewEvents))
	}

	evt := searchNewEvents[0]
	if evt.Query != "a" {
		t.Errorf("Expected query='a', got '%s'", evt.Query)
	}
	if !evt.Sort {
		t.Error("Expected sort=true")
	}

	matcherResetEvents := recorder.findEvents(DiagEvtMatcherReset)
	if len(matcherResetEvents) != 1 {
		t.Fatalf("Expected 1 MatcherReset event, got %d", len(matcherResetEvents))
	}

	resetEvt := matcherResetEvents[0]
	if !resetEvt.Cancel {
		t.Error("Expected cancel=true for EvtSearchNew")
	}
	if resetEvt.Final {
		t.Error("Expected final=false for EvtSearchNew (reading=true)")
	}
	if resetEvt.Query != "a" {
		t.Errorf("Expected query='a' in MatcherReset, got '%s'", resetEvt.Query)
	}

	t.Log("✓ EvtSearchNew decision verified: cancel=true, final=false, query correctly passed")

	recorder.Clear()
	s.handleEvtSearchNew([]rune("ap"), false)

	events2 := recorder.Events()
	t.Logf("\nEvents for EvtSearchNew (reading=false):")
	for i, e := range events2 {
		t.Logf("  [%d] %s", i, e.Type.String())
	}

	matcherResetEvents2 := recorder.findEvents(DiagEvtMatcherReset)
	if len(matcherResetEvents2) != 1 {
		t.Fatalf("Expected 1 MatcherReset event, got %d", len(matcherResetEvents2))
	}

	resetEvt2 := matcherResetEvents2[0]
	if !resetEvt2.Cancel {
		t.Error("Expected cancel=true for EvtSearchNew")
	}
	if !resetEvt2.Final {
		t.Error("Expected final=true for EvtSearchNew (reading=false)")
	}

	t.Log("✓ EvtSearchNew (reading=false) decision verified: cancel=true, final=true")
}

func TestScheduler_Reload_Decision(t *testing.T) {
	recorder := setupTestRecorder(t)
	s := newTestScheduler()
	s.addItems("apple", "apricot", "banana")

	t.Logf("Initial revision: major=%d, minor=%d", s.inputRevision.major, s.inputRevision.minor)

	recorder.Clear()
	s.handleReload("ls -la")

	events := recorder.Events()

	t.Logf("\nEvents for reload:")
	for i, e := range events {
		t.Logf("  [%d] %s", i, e.Type.String())
	}

	bumpMajorEvents := recorder.findEvents(DiagEvtRevisionBumpMajor)
	if len(bumpMajorEvents) != 1 {
		t.Fatalf("Expected 1 RevisionBumpMajor event, got %d", len(bumpMajorEvents))
	}

	revEvt := bumpMajorEvents[0]
	if revEvt.Revision.major != 2 {
		t.Errorf("Expected new revision major=2, got %d", revEvt.Revision.major)
	}
	if revEvt.Revision.minor != 0 {
		t.Errorf("Expected new revision minor=0, got %d", revEvt.Revision.minor)
	}

	oldRev, ok := revEvt.Details["oldRevision"].(revision)
	if ok {
		t.Logf("  Old revision: major=%d, minor=%d", oldRev.major, oldRev.minor)
		if oldRev.major != 1 {
			t.Errorf("Expected old revision major=1, got %d", oldRev.major)
		}
	}

	readerRestartEvents := recorder.findEvents(DiagEvtReaderRestart)
	if len(readerRestartEvents) != 1 {
		t.Fatalf("Expected 1 ReaderRestart event, got %d", len(readerRestartEvents))
	}

	restartEvt := readerRestartEvents[0]
	cmd, ok := restartEvt.Details["command"].(string)
	if !ok || cmd != "ls -la" {
		t.Errorf("Expected command='ls -la', got '%v'", restartEvt.Details["command"])
	}

	t.Logf("\n✓ Reload flow verified:")
	t.Logf("  - RevisionBumpMajor: {1,0} -> {2,0}")
	t.Logf("  - ReaderRestart: command='ls -la'")
	t.Logf("  - New snapshot revision: major=%d, minor=%d", s.snapshotRevision.major, s.snapshotRevision.minor)
}

func TestScheduler_FullIncrementalReadFlow(t *testing.T) {
	recorder := setupTestRecorder(t)
	s := newTestScheduler()

	s.addItems("apple")
	s.addItems("apricot")

	t.Log("=== Testing full incremental read flow ===")
	t.Logf("Initial revision: major=%d, minor=%d", s.inputRevision.major, s.inputRevision.minor)

	recorder.Clear()

	t.Log("\n[1] First batch: EvtReadNew")
	s.handleEvtReadNew()

	t.Log("\n[2] Second batch: EvtReadNew (more data)")
	s.addItems("banana")
	s.handleEvtReadNew()

	t.Log("\n[3] Read complete: EvtReadFin")
	s.handleEvtReadFin()

	events := recorder.Events()

	t.Logf("\n=== Event sequence (%d events) ===", len(events))
	for i, e := range events {
		t.Logf("  [%d] %s", i, e.Type.String())
	}

	matcherResetEvents := recorder.findEvents(DiagEvtMatcherReset)
	if len(matcherResetEvents) != 3 {
		t.Fatalf("Expected 3 MatcherReset events, got %d", len(matcherResetEvents))
	}

	t.Log("\n=== Verifying MatcherReset decisions ===")
	for i, evt := range matcherResetEvents {
		t.Logf("  [%d] cancel=%v, final=%v, query='%s', revision={%d,%d}",
			i, evt.Cancel, evt.Final, evt.Query, evt.Revision.major, evt.Revision.minor)
	}

	if matcherResetEvents[0].Cancel {
		t.Error("Expected [0] cancel=false (EvtReadNew)")
	}
	if matcherResetEvents[0].Final {
		t.Error("Expected [0] final=false (EvtReadNew, reading=true)")
	}

	if matcherResetEvents[1].Cancel {
		t.Error("Expected [1] cancel=false (EvtReadNew)")
	}
	if matcherResetEvents[1].Final {
		t.Error("Expected [1] final=false (EvtReadNew, reading=true)")
	}

	if matcherResetEvents[2].Cancel {
		t.Error("Expected [2] cancel=false (EvtReadFin)")
	}
	if !matcherResetEvents[2].Final {
		t.Error("Expected [2] final=true (EvtReadFin, reading=false)")
	}

	if matcherResetEvents[2].Revision.minor < matcherResetEvents[0].Revision.minor {
		t.Error("Expected revision.minor to increase with each batch")
	}

	t.Log("\n✓ Full incremental read flow verified:")
	t.Log("  - All EvtReadNew/EvtReadFin use cancel=false")
	t.Log("  - EvtReadNew uses final=false, EvtReadFin uses final=true")
	t.Log("  - Revision correctly updates with each batch")
}

func TestScheduler_QuickQueryInputFlow(t *testing.T) {
	recorder := setupTestRecorder(t)
	s := newTestScheduler()
	s.addItems("apple", "apricot", "banana", "cherry")

	t.Log("=== Testing quick query input flow ===")
	t.Logf("Initial revision: major=%d, minor=%d", s.inputRevision.major, s.inputRevision.minor)

	recorder.Clear()

	t.Log("\n[1] User inputs 'a' (reading=true)")
	s.handleEvtSearchNew([]rune("a"), true)

	t.Log("\n[2] User quickly inputs 'ap' (reading=true)")
	s.handleEvtSearchNew([]rune("ap"), true)

	t.Log("\n[3] User quickly inputs 'app' (reading=false, data loaded)")
	s.handleEvtSearchNew([]rune("app"), false)

	events := recorder.Events()

	t.Logf("\n=== Event sequence (%d events) ===", len(events))
	for i, e := range events {
		switch e.Type {
		case DiagEvtSearchNew:
			t.Logf("  [%d] %s: query='%s'", i, e.Type.String(), e.Query)
		case DiagEvtMatcherReset:
			t.Logf("  [%d] %s: query='%s', cancel=%v, final=%v",
				i, e.Type.String(), e.Query, e.Cancel, e.Final)
		default:
			t.Logf("  [%d] %s", i, e.Type.String())
		}
	}

	searchNewEvents := recorder.findEvents(DiagEvtSearchNew)
	if len(searchNewEvents) != 3 {
		t.Fatalf("Expected 3 SearchNew events, got %d", len(searchNewEvents))
	}

	matcherResetEvents := recorder.findEvents(DiagEvtMatcherReset)
	if len(matcherResetEvents) != 3 {
		t.Fatalf("Expected 3 MatcherReset events, got %d", len(matcherResetEvents))
	}

	t.Log("\n=== Verifying MatcherReset decisions ===")
	for i, evt := range matcherResetEvents {
		if !evt.Cancel {
			t.Errorf("Expected [%d] cancel=true (EvtSearchNew always cancels)", i)
		}
	}

	if matcherResetEvents[0].Final {
		t.Error("Expected [0] final=false (reading=true)")
	}
	if matcherResetEvents[1].Final {
		t.Error("Expected [1] final=false (reading=true)")
	}
	if !matcherResetEvents[2].Final {
		t.Error("Expected [2] final=true (reading=false)")
	}

	expectedQueries := []string{"a", "ap", "app"}
	for i, expected := range expectedQueries {
		if matcherResetEvents[i].Query != expected {
			t.Errorf("Expected [%d] query='%s', got '%s'", i, expected, matcherResetEvents[i].Query)
		}
	}

	t.Log("\n✓ Quick query input flow verified:")
	t.Log("  - All EvtSearchNew use cancel=true (stale search must be cancelled)")
	t.Log("  - final depends on reading state")
	t.Log("  - Query correctly passed through each step")
}

// ============================================================================
// 真实组件链路测试 - 通过真实组件触发
// ============================================================================

func TestReal_Reader_IncrementalRead(t *testing.T) {
	recorder := setupTestRecorder(t)

	strs := []string{}
	eb := util.NewEventBox()
	exec := util.NewExecutor("")

	reader := NewReader(
		func(s []byte) bool {
			strs = append(strs, string(s))
			return true
		},
		eb, exec, false, true)

	reader.startEventPoller()

	inputChan := make(chan string, 10)

	recorder.Clear()

	go reader.ReadSource(inputChan, nil, walkerOpts{}, nil, "", nil, nil)

	t.Log("=== Testing real Reader incremental read ===")

	t.Log("\n[1] Sending 'apple'")
	inputChan <- "apple"
	time.Sleep(readerPollIntervalMin * 2)

	t.Log("\n[2] Sending 'apricot'")
	inputChan <- "apricot"
	time.Sleep(readerPollIntervalMin * 2)

	t.Log("\n[3] Sending 'banana'")
	inputChan <- "banana"
	time.Sleep(readerPollIntervalMin * 2)

	t.Log("\n[4] Closing input channel (trigger ReadFin)")
	close(inputChan)
	time.Sleep(readerPollIntervalMax)

	events := recorder.Events()

	t.Logf("\n=== Event sequence (%d events) ===", len(events))
	for i, e := range events {
		t.Logf("  [%d] %s", i, e.Type.String())
	}

	readNewCount := recorder.eventCount(DiagEvtReadNew)
	if readNewCount < 1 {
		t.Error("Expected at least 1 ReadNew event from real Reader")
	}

	readFinCount := recorder.eventCount(DiagEvtReadFin)
	if readFinCount != 1 {
		t.Errorf("Expected exactly 1 ReadFin event, got %d", readFinCount)
	}

	var firstReadNewIdx = -1
	var readFinIdx = -1
	for i, evt := range events {
		switch evt.Type {
		case DiagEvtReadNew:
			if firstReadNewIdx < 0 {
				firstReadNewIdx = i
			}
		case DiagEvtReadFin:
			readFinIdx = i
		}
	}

	if firstReadNewIdx >= 0 && readFinIdx >= 0 {
		if firstReadNewIdx > readFinIdx {
			t.Error("ReadNew should come before ReadFin")
		}
	}

	t.Logf("\n✓ Real Reader incremental read verified:")
	t.Logf("  - ReadNew events: %d", readNewCount)
	t.Logf("  - ReadFin events: %d", readFinCount)
	t.Logf("  - Items read: %d", len(strs))
}

func TestReal_Matcher_ResetFlow(t *testing.T) {
	recorder := setupTestRecorder(t)
	sortCriteria = []criterion{byScore, byLength}

	cache := NewChunkCache()
	cl := NewChunkList(cache, func(item *Item, s []byte) bool {
		item.text = util.ToChars(s)
		return true
	})

	cl.Push([]byte("test1"))
	cl.Push([]byte("test2"))

	snapshot, _, _ := cl.Snapshot(0)

	eb := util.NewEventBox()
	patternBuilder := simplePatternBuilder(cache)

	matcher := NewMatcher(cache, patternBuilder, true, false, eb, revision{}, 1)

	go matcher.Loop()
	defer matcher.Stop()

	t.Log("=== Testing real Matcher reset flow ===")

	t.Log("\n[1] Reset with cancel=false (ReqRetry)")
	recorder.Clear()
	matcher.Reset(snapshot, []rune("t"), false, false, true, revision{major: 5, minor: 3})
	time.Sleep(50 * time.Millisecond)

	events := recorder.Events()
	t.Logf("\nEvents after cancel=false:")
	for i, e := range events {
		t.Logf("  [%d] %s", i, e.Type.String())
	}

	if !recorder.hasEvent(DiagEvtReqRetry) {
		t.Error("Expected ReqRetry event when cancel=false")
	}
	if recorder.hasEvent(DiagEvtReqReset) {
		t.Error("Did not expect ReqReset event when cancel=false")
	}

	reqRetryEvents := recorder.findEvents(DiagEvtReqRetry)
	if len(reqRetryEvents) > 0 {
		evt := reqRetryEvents[0]
		if evt.Revision.major != 5 || evt.Revision.minor != 3 {
			t.Errorf("Expected revision {5, 3}, got {%d, %d}", evt.Revision.major, evt.Revision.minor)
		}
		if evt.Final {
			t.Error("Expected Final=false")
		}
		if !evt.Sort {
			t.Error("Expected Sort=true")
		}
	}

	t.Log("\n[2] Reset with cancel=true (ReqReset)")
	recorder.Clear()
	matcher.Reset(snapshot, []rune("te"), true, true, false, revision{major: 5, minor: 4})
	time.Sleep(50 * time.Millisecond)

	events2 := recorder.Events()
	t.Logf("\nEvents after cancel=true:")
	for i, e := range events2 {
		t.Logf("  [%d] %s", i, e.Type.String())
	}

	if !recorder.hasEvent(DiagEvtReqReset) {
		t.Error("Expected ReqReset event when cancel=true")
	}

	reqResetEvents := recorder.findEvents(DiagEvtReqReset)
	if len(reqResetEvents) > 0 {
		evt := reqResetEvents[0]
		if evt.Revision.major != 5 || evt.Revision.minor != 4 {
			t.Errorf("Expected revision {5, 4}, got {%d, %d}", evt.Revision.major, evt.Revision.minor)
		}
		if !evt.Final {
			t.Error("Expected Final=true")
		}
		if evt.Sort {
			t.Error("Expected Sort=false")
		}
	}

	t.Log("\n✓ Real Matcher reset flow verified:")
	t.Log("  - cancel=false → ReqRetry")
	t.Log("  - cancel=true → ReqReset")
	t.Log("  - revision, final, sort parameters correctly passed")
}
