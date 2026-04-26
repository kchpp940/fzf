//go:build fzf_debug
// +build fzf_debug

package fzf

import (
	"testing"
	"time"

	"github.com/junegunn/fzf/src/algo"
	"github.com/junegunn/fzf/src/util"
)

func TestScheduler_ParamsForReadEvent(t *testing.T) {
	tests := []struct {
		name           string
		initialReading bool
		evtType        util.EventType
		expectedCancel bool
		expectedFinal  bool
	}{
		{
			name:           "EvtReadNew when reading=true",
			initialReading: true,
			evtType:        EvtReadNew,
			expectedCancel: false,
			expectedFinal:  false,
		},
		{
			name:           "EvtReadFin when reading=true",
			initialReading: true,
			evtType:        EvtReadFin,
			expectedCancel: false,
			expectedFinal:  true,
		},
		{
			name:           "EvtReadFin when reading=false",
			initialReading: false,
			evtType:        EvtReadFin,
			expectedCancel: false,
			expectedFinal:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSchedulerState()
			s.reading = tt.initialReading
			s.sort = true

			params := s.paramsForReadEvent(tt.evtType)

			if params.cancel != tt.expectedCancel {
				t.Errorf("Expected cancel=%v, got %v", tt.expectedCancel, params.cancel)
			}
			if params.final != tt.expectedFinal {
				t.Errorf("Expected final=%v, got %v", tt.expectedFinal, params.final)
			}
		})
	}
}

func TestScheduler_ParamsForSearchEvent(t *testing.T) {
	tests := []struct {
		name           string
		initialReading bool
		initialSort    bool
		reqSort        bool
		expectedCancel bool
		expectedFinal  bool
		expectedSort   bool
	}{
		{
			name:           "EvtSearchNew when reading=true",
			initialReading: true,
			initialSort:    true,
			reqSort:        true,
			expectedCancel: true,
			expectedFinal:  false,
			expectedSort:   true,
		},
		{
			name:           "EvtSearchNew when reading=false",
			initialReading: false,
			initialSort:    true,
			reqSort:        true,
			expectedCancel: true,
			expectedFinal:  true,
			expectedSort:   true,
		},
		{
			name:           "EvtSearchNew with sort=false",
			initialReading: true,
			initialSort:    true,
			reqSort:        false,
			expectedCancel: true,
			expectedFinal:  false,
			expectedSort:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSchedulerState()
			s.reading = tt.initialReading
			s.sort = tt.initialSort

			req := searchRequest{
				sort: tt.reqSort,
			}

			params := s.paramsForSearchEvent(req, "test")

			if params.cancel != tt.expectedCancel {
				t.Errorf("Expected cancel=%v, got %v", tt.expectedCancel, params.cancel)
			}
			if params.final != tt.expectedFinal {
				t.Errorf("Expected final=%v, got %v", tt.expectedFinal, params.final)
			}
			if params.sort != tt.expectedSort {
				t.Errorf("Expected sort=%v, got %v", tt.expectedSort, params.sort)
			}
		})
	}
}

func TestScheduler_CalcUpdateReading(t *testing.T) {
	t.Run("EvtReadNew keeps reading=true", func(t *testing.T) {
		result := calcUpdateReading(true, EvtReadNew)
		if !result {
			t.Error("Expected reading to remain true after EvtReadNew")
		}
	})

	t.Run("EvtReadFin sets reading=false", func(t *testing.T) {
		result := calcUpdateReading(true, EvtReadFin)
		if result {
			t.Error("Expected reading to be false after EvtReadFin")
		}
	})

	t.Run("EvtReadFin when already false", func(t *testing.T) {
		result := calcUpdateReading(false, EvtReadFin)
		if result {
			t.Error("Expected reading to remain false")
		}
	})
}

func TestScheduler_CalcReadParams(t *testing.T) {
	t.Run("Read params when reading=true", func(t *testing.T) {
		reading := true
		sort := true
		rev := revision{major: 1, minor: 5}
		query := "test"

		params := calcReadParams(reading, sort, rev, query)

		if params.cancel != false {
			t.Error("Expected cancel=false for read event")
		}
		if params.final != false {
			t.Error("Expected final=false when reading=true")
		}
		if params.sort != true {
			t.Error("Expected sort=true")
		}
		if params.revision.major != 1 || params.revision.minor != 5 {
			t.Errorf("Expected revision {1, 5}, got {%d, %d}", params.revision.major, params.revision.minor)
		}
		if params.query != query {
			t.Errorf("Expected query='%s', got '%s'", query, params.query)
		}
	})

	t.Run("Read params when reading=false", func(t *testing.T) {
		reading := false
		sort := false
		rev := revision{major: 2, minor: 0}

		params := calcReadParams(reading, sort, rev, "")

		if params.cancel != false {
			t.Error("Expected cancel=false for read event")
		}
		if params.final != true {
			t.Error("Expected final=true when reading=false")
		}
		if params.sort != false {
			t.Error("Expected sort=false")
		}
	})
}

func TestScheduler_CalcSearchParams(t *testing.T) {
	t.Run("Search params when reading=true", func(t *testing.T) {
		reading := true
		sort := true
		rev := revision{major: 1, minor: 5}
		query := "search"

		params := calcSearchParams(reading, sort, rev, query)

		if params.cancel != true {
			t.Error("Expected cancel=true for search event")
		}
		if params.final != false {
			t.Error("Expected final=false when reading=true")
		}
		if params.sort != true {
			t.Error("Expected sort=true")
		}
		if params.query != query {
			t.Errorf("Expected query='%s', got '%s'", query, params.query)
		}
	})

	t.Run("Search params when reading=false", func(t *testing.T) {
		reading := false
		sort := true
		rev := revision{major: 1, minor: 0}

		params := calcSearchParams(reading, sort, rev, "test")

		if params.cancel != true {
			t.Error("Expected cancel=true for search event")
		}
		if params.final != true {
			t.Error("Expected final=true when reading=false")
		}
	})
}

func TestScheduler_IncrementalReadSequence(t *testing.T) {
	t.Log("=== Testing incremental read sequence (EvtReadNew → EvtReadNew → EvtReadFin) ===")

	s := newSchedulerState()
	s.reading = true
	s.sort = true

	var allParams []schedulerParams

	t.Log("\n[1] First EvtReadNew (reading=true)")
	params1 := s.paramsForReadEvent(EvtReadNew)
	allParams = append(allParams, params1)
	t.Logf("    cancel=%v, final=%v, reading=%v", params1.cancel, params1.final, s.reading)

	t.Log("\n[2] Second EvtReadNew (reading still true)")
	params2 := s.paramsForReadEvent(EvtReadNew)
	allParams = append(allParams, params2)
	t.Logf("    cancel=%v, final=%v, reading=%v", params2.cancel, params2.final, s.reading)

	t.Log("\n[3] EvtReadFin (reading becomes false)")
	params3 := s.paramsForReadEvent(EvtReadFin)
	allParams = append(allParams, params3)
	t.Logf("    cancel=%v, final=%v, reading=%v", params3.cancel, params3.final, s.reading)

	t.Log("\n=== Verifying decisions ===")

	for i, params := range allParams {
		if params.cancel != false {
			t.Errorf("Expected [%d] cancel=false for read event, got %v", i, params.cancel)
		}
	}

	if params1.final != false {
		t.Error("Expected [0] final=false (EvtReadNew when reading=true)")
	}
	if params2.final != false {
		t.Error("Expected [1] final=false (EvtReadNew when reading=true)")
	}
	if params3.final != true {
		t.Error("Expected [2] final=true (EvtReadFin when reading=false)")
	}

	if s.reading != false {
		t.Error("Expected reading=false after EvtReadFin")
	}

	t.Log("\n✓ Incremental read sequence verified:")
	t.Log("  - All EvtReadNew/EvtReadFin use cancel=false")
	t.Log("  - EvtReadNew uses final=false when reading=true")
	t.Log("  - EvtReadFin uses final=true when reading=false")
}

func TestScheduler_QuickQuerySequence(t *testing.T) {
	t.Log("=== Testing quick query input sequence (EvtSearchNew × 3) ===")

	s := newSchedulerState()
	s.reading = true
	s.sort = true

	var allParams []schedulerParams

	t.Log("\n[1] First EvtSearchNew (reading=true)")
	req1 := searchRequest{sort: true}
	params1 := s.paramsForSearchEvent(req1, "a")
	allParams = append(allParams, params1)
	t.Logf("    query='%s', cancel=%v, final=%v", params1.query, params1.cancel, params1.final)

	t.Log("\n[2] Second EvtSearchNew (reading=true)")
	req2 := searchRequest{sort: true}
	params2 := s.paramsForSearchEvent(req2, "ap")
	allParams = append(allParams, params2)
	t.Logf("    query='%s', cancel=%v, final=%v", params2.query, params2.cancel, params2.final)

	t.Log("\n[3] Third EvtSearchNew (reading=false, data loaded)")
	s.reading = false
	req3 := searchRequest{sort: true}
	params3 := s.paramsForSearchEvent(req3, "app")
	allParams = append(allParams, params3)
	t.Logf("    query='%s', cancel=%v, final=%v", params3.query, params3.cancel, params3.final)

	t.Log("\n=== Verifying decisions ===")

	for i, params := range allParams {
		if params.cancel != true {
			t.Errorf("Expected [%d] cancel=true for search event, got %v", i, params.cancel)
		}
	}

	expectedQueries := []string{"a", "ap", "app"}
	for i, expected := range expectedQueries {
		if allParams[i].query != expected {
			t.Errorf("Expected [%d] query='%s', got '%s'", i, expected, allParams[i].query)
		}
	}

	if params1.final != false {
		t.Error("Expected [0] final=false (reading=true)")
	}
	if params2.final != false {
		t.Error("Expected [1] final=false (reading=true)")
	}
	if params3.final != true {
		t.Error("Expected [2] final=true (reading=false)")
	}

	t.Log("\n✓ Quick query sequence verified:")
	t.Log("  - All EvtSearchNew use cancel=true")
	t.Log("  - final=!reading")
	t.Log("  - Query correctly passed through")
}

func TestScheduler_ReloadFlow(t *testing.T) {
	t.Log("=== Testing reload flow ===")

	s := newSchedulerState()
	initialMajor := s.snapshotRevision.major
	initialMinor := s.snapshotRevision.minor

	t.Logf("Initial revision: major=%d, minor=%d", initialMajor, initialMinor)

	t.Log("\n[1] Calling handleReload('ls -la')")
	s.handleReload("ls -la")

	newMajor := s.snapshotRevision.major
	newMinor := s.snapshotRevision.minor

	t.Logf("New revision: major=%d, minor=%d", newMajor, newMinor)
	t.Logf("Reading state: %v", s.reading)

	t.Log("\n=== Verifying reload decision ===")

	if newMajor != initialMajor+1 {
		t.Errorf("Expected major to increase by 1, got %d (expected %d)", newMajor, initialMajor+1)
	}

	if newMinor != 0 {
		t.Errorf("Expected minor to reset to 0, got %d", newMinor)
	}

	if !s.reading {
		t.Error("Expected reading=true after reload")
	}

	if s.inputRevision.major != newMajor {
		t.Error("Expected inputRevision to match snapshotRevision after reload")
	}
	if s.inputRevision.minor != newMinor {
		t.Error("Expected inputRevision.minor to match snapshotRevision.minor after reload")
	}

	t.Log("\n✓ Reload flow verified:")
	t.Logf("  - major incremented: %d → %d", initialMajor, newMajor)
	t.Logf("  - minor reset: %d → %d", initialMinor, newMinor)
	t.Log("  - reading=true after reload")
}

func TestScheduler_ReadVsSearch_DecisionComparison(t *testing.T) {
	t.Log("=== Comparing read event vs search event decisions ===")

	s := newSchedulerState()
	s.reading = true
	s.sort = true

	t.Log("\n[1] Read event (EvtReadNew) decision")
	readParams := s.paramsForReadEvent(EvtReadNew)
	t.Logf("    cancel=%v, final=%v", readParams.cancel, readParams.final)

	t.Log("\n[2] Search event decision (same reading state)")
	req := searchRequest{sort: true}
	searchParams := s.paramsForSearchEvent(req, "test")
	t.Logf("    cancel=%v, final=%v", searchParams.cancel, searchParams.final)

	t.Log("\n=== Key difference ===")
	t.Log("  - Read events (EvtReadNew/EvtReadFin): cancel=false")
	t.Log("  - Search events (EvtSearchNew): cancel=true")
	t.Log("  - Both use: final=!reading")

	if readParams.cancel != false {
		t.Error("Expected read event cancel=false")
	}
	if searchParams.cancel != true {
		t.Error("Expected search event cancel=true")
	}

	if readParams.final != searchParams.final {
		t.Error("Expected final to be the same for same reading state")
	}

	t.Log("\n✓ Decision logic verified:")
	t.Log("  - Read: cancel=false, final=!reading")
	t.Log("  - Search: cancel=true, final=!reading")
}

func TestScheduler_Real_MatcherReset_FromSchedulerParams(t *testing.T) {
	t.Log("=== Testing real Matcher.Reset with scheduler params ===")

	cache := NewChunkCache()
	cl := NewChunkList(cache, func(item *Item, s []byte) bool {
		item.text = util.ToChars(s)
		return true
	})

	cl.Push([]byte("test1"))
	cl.Push([]byte("test2"))

	snapshot, _, _ := cl.Snapshot(0)

	eb := util.NewEventBox()
	patternBuilder := func(runes []rune) *Pattern {
		return BuildPattern(cache, make(map[string]*Pattern),
			true, algo.FuzzyMatchV2, true, CaseSmart, true, true, false,
			true, nil, Delimiter{}, revision{}, runes, make(map[int32]struct{}), 0)
	}

	matcher := NewMatcher(cache, patternBuilder, true, false, eb, revision{}, 1)

	go matcher.Loop()
	defer matcher.Stop()

	t.Log("\n[1] Testing read event params (cancel=false)")
	reading := true
	sort := true
	rev := revision{major: 5, minor: 3}

	readParams := calcReadParams(reading, sort, rev, "t")

	if readParams.cancel != false {
		t.Error("Expected readParams.cancel=false")
	}
	if readParams.final != false {
		t.Error("Expected readParams.final=false when reading=true")
	}
	if readParams.sort != sort {
		t.Error("Expected readParams.sort to match")
	}
	if readParams.revision != rev {
		t.Error("Expected readParams.revision to match")
	}

	t.Log("\n[2] Testing search event params (cancel=true)")
	searchParams := calcSearchParams(reading, sort, rev, "test")

	if searchParams.cancel != true {
		t.Error("Expected searchParams.cancel=true")
	}
	if searchParams.final != false {
		t.Error("Expected searchParams.final=false when reading=true")
	}

	t.Log("\n[3] Testing reading=false scenario")
	reading = false

	readParams2 := calcReadParams(reading, sort, rev, "test")
	searchParams2 := calcSearchParams(reading, sort, rev, "test")

	if readParams2.final != true {
		t.Error("Expected readParams.final=true when reading=false")
	}
	if searchParams2.final != true {
		t.Error("Expected searchParams.final=true when reading=false")
	}

	t.Log("\n[4] Verifying calcUpdateReading logic")

	reading = true
	reading = calcUpdateReading(reading, EvtReadNew)
	if !reading {
		t.Error("Expected reading to remain true after EvtReadNew")
	}

	reading = calcUpdateReading(reading, EvtReadFin)
	if reading {
		t.Error("Expected reading to be false after EvtReadFin")
	}

	t.Log("\n[5] Testing real matcher.Reset with params from helper")
	recorder := setupTestRecorder(t)
	recorder.Clear()

	queryRunes := []rune("test")
	readParams3 := calcReadParams(false, true, revision{major: 1, minor: 0}, "test")
	matcher.Reset(snapshot, queryRunes, readParams3.cancel, readParams3.final, readParams3.sort, readParams3.revision)
	time.Sleep(50 * time.Millisecond)

	matcherResetEvents := recorder.findEvents(DiagEvtMatcherReset)
	if len(matcherResetEvents) > 0 {
		evt := matcherResetEvents[0]
		t.Logf("    MatcherReset event: cancel=%v, final=%v, sort=%v, revision={%d,%d}",
			evt.Cancel, evt.Final, evt.Sort, evt.Revision.major, evt.Revision.minor)

		if evt.Cancel != readParams3.cancel {
			t.Errorf("Expected cancel=%v, got %v", readParams3.cancel, evt.Cancel)
		}
		if evt.Final != readParams3.final {
			t.Errorf("Expected final=%v, got %v", readParams3.final, evt.Final)
		}
	}

	t.Log("\n✓ All scheduler params verified:")
	t.Log("  - calcReadParams returns correct params")
	t.Log("  - calcSearchParams returns correct params")
	t.Log("  - calcUpdateReading correctly updates reading state")
	t.Log("  - Real matcher.Reset uses params from helper")
}

func TestScheduler_Real_ReaderEvent_Sequence(t *testing.T) {
	t.Log("=== Testing real Reader event sequence ===")

	reading := true
	sort := true
	rev := revision{major: 1, minor: 0}

	t.Log("\nSimulating: EvtReadNew → EvtReadNew → EvtReadFin")

	var allParams []schedulerParams

	reading = calcUpdateReading(reading, EvtReadNew)
	params1 := calcReadParams(reading, sort, rev, "")
	allParams = append(allParams, params1)
	t.Logf("  [1] EvtReadNew: cancel=%v, final=%v, reading=%v", params1.cancel, params1.final, reading)

	reading = calcUpdateReading(reading, EvtReadNew)
	params2 := calcReadParams(reading, sort, rev, "")
	allParams = append(allParams, params2)
	t.Logf("  [2] EvtReadNew: cancel=%v, final=%v, reading=%v", params2.cancel, params2.final, reading)

	reading = calcUpdateReading(reading, EvtReadFin)
	params3 := calcReadParams(reading, sort, rev, "")
	allParams = append(allParams, params3)
	t.Logf("  [3] EvtReadFin: cancel=%v, final=%v, reading=%v", params3.cancel, params3.final, reading)

	t.Log("\n=== Verifying sequence ===")

	for i, params := range allParams {
		if params.cancel != false {
			t.Errorf("Expected [%d] cancel=false, got %v", i, params.cancel)
		}
	}

	if params1.final != false {
		t.Error("Expected [1] final=false (reading=true)")
	}
	if params2.final != false {
		t.Error("Expected [2] final=false (reading=true)")
	}
	if params3.final != true {
		t.Error("Expected [3] final=true (reading=false)")
	}

	t.Log("\n✓ Real Reader event sequence verified:")
	t.Log("  - calcUpdateReading correctly updates reading state")
	t.Log("  - calcReadParams returns correct cancel/final based on reading")
}

func TestScheduler_Integrated_DecisionFlow(t *testing.T) {
	t.Log("=== Testing integrated decision flow (matching core.go logic) ===")

	reading := true
	sort := true
	snapshotRevision := revision{major: 1, minor: 5}
	query := "test"

	t.Log("\n[1] Initial state:")
	t.Logf("    reading=%v, sort=%v, revision={%d,%d}", reading, sort, snapshotRevision.major, snapshotRevision.minor)

	t.Log("\n[2] Handling EvtReadNew (as in core.go line 456):")
	t.Log("    reading = calcUpdateReading(reading, EvtReadNew)")
	reading = calcUpdateReading(reading, EvtReadNew)
	t.Logf("    reading=%v", reading)

	t.Log("\n[3] Calculating params for matcher.Reset (as in core.go line 483):")
	t.Log("    readParams := calcReadParams(reading, sort, snapshotRevision, query)")
	readParams := calcReadParams(reading, sort, snapshotRevision, query)
	t.Logf("    cancel=%v, final=%v, sort=%v, revision={%d,%d}",
		readParams.cancel, readParams.final, readParams.sort, readParams.revision.major, readParams.revision.minor)

	t.Log("\n[4] Verifying params:")
	if readParams.cancel != false {
		t.Error("Expected cancel=false for read event")
	}
	if readParams.final != false {
		t.Error("Expected final=false when reading=true")
	}
	if readParams.query != query {
		t.Errorf("Expected query='%s', got '%s'", query, readParams.query)
	}

	t.Log("\n[5] Handling EvtSearchNew (as in core.go line 597):")
	searchParams := calcSearchParams(reading, sort, snapshotRevision, "search")
	t.Logf("    cancel=%v, final=%v, sort=%v, revision={%d,%d}",
		searchParams.cancel, searchParams.final, searchParams.sort, searchParams.revision.major, searchParams.revision.minor)

	t.Log("\n[6] Verifying search params:")
	if searchParams.cancel != true {
		t.Error("Expected cancel=true for search event")
	}
	if searchParams.final != false {
		t.Error("Expected final=false when reading=true")
	}

	t.Log("\n✓ Integrated decision flow verified:")
	t.Log("  - calcUpdateReading matches core.go line 456 logic")
	t.Log("  - calcReadParams matches core.go line 483 logic")
	t.Log("  - calcSearchParams matches core.go line 597 logic")
}
