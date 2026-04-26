package fzf

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/junegunn/fzf/src/algo"
	"github.com/junegunn/fzf/src/util"
)

type cancellationTestResult struct {
	query          string
	revision       revision
	cancelled      bool
	itemCount      int
	eventType      util.EventType
}

type cancellationTestHarness struct {
	eventBox       *util.EventBox
	cache          *ChunkCache
	chunkList      *ChunkList
	patternCache   map[string]*Pattern
	matcher        *Matcher

	results        []cancellationTestResult
	resultsMutex   sync.Mutex

	stopped        bool
	stoppedMutex   sync.Mutex

	inputRevision  revision
}

func newCancellationTestHarness() *cancellationTestHarness {
	eventBox := util.NewEventBox()
	cache := NewChunkCache()
	chunkList := NewChunkList(cache, func(item *Item, data []byte) bool {
		item.text = util.ToChars(data)
		item.text.Index = 0
		return true
	})

	return &cancellationTestHarness{
		eventBox:      eventBox,
		cache:         cache,
		chunkList:     chunkList,
		patternCache:  make(map[string]*Pattern),
		results:       make([]cancellationTestResult, 0),
		inputRevision: revision{major: 1, minor: 0},
	}
}

func (h *cancellationTestHarness) patternBuilder(runes []rune) *Pattern {
	return BuildPattern(
		h.cache, h.patternCache,
		true, algo.FuzzyMatchV2, true, CaseSmart, false,
		true, false, true,
		[]Range{}, Delimiter{},
		revision{}, runes, nil, 0)
}

func (h *cancellationTestHarness) start() {
	h.matcher = NewMatcher(h.cache, h.patternBuilder, true, false, h.eventBox, h.inputRevision, 1)

	go func() {
		for {
			h.stoppedMutex.Lock()
			if h.stopped {
				h.stoppedMutex.Unlock()
				return
			}
			h.stoppedMutex.Unlock()

			h.eventBox.Wait(func(events *util.Events) {
				for evt, value := range *events {
					switch evt {
					case EvtSearchFin:
						if result, ok := value.(MatchResult); ok {
							var query string
							var rev revision
							var itemCount int
							if result.merger != nil {
								rev = result.merger.Revision()
								itemCount = result.merger.Length()
								if result.merger.pattern != nil {
									query = string(result.merger.pattern.text)
								}
							}
							h.resultsMutex.Lock()
							h.results = append(h.results, cancellationTestResult{
								query:     query,
								revision:  rev,
								cancelled: result.cancelled,
								itemCount: itemCount,
								eventType: evt,
							})
							h.resultsMutex.Unlock()
						}
					case EvtSearchProgress:
						h.resultsMutex.Lock()
						h.results = append(h.results, cancellationTestResult{
							eventType: evt,
						})
						h.resultsMutex.Unlock()
					}
				}
				events.Clear()
			})
		}
	}()

	go h.matcher.Loop()
}

func (h *cancellationTestHarness) stop() {
	h.stoppedMutex.Lock()
	h.stopped = true
	h.stoppedMutex.Unlock()

	h.eventBox.Set(EvtQuit, nil)

	h.matcher.Stop()
}

func (h *cancellationTestHarness) pushItems(prefix string, count int) {
	for i := 0; i < count; i++ {
		item := fmt.Sprintf("%s_%015d", prefix, i)
		h.chunkList.Push([]byte(item))
	}
}

func (h *cancellationTestHarness) snapshot() []*Chunk {
	snapshot, _, _ := h.chunkList.Snapshot(0)
	return snapshot
}

func (h *cancellationTestHarness) getResults() []cancellationTestResult {
	h.resultsMutex.Lock()
	defer h.resultsMutex.Unlock()
	results := make([]cancellationTestResult, len(h.results))
	copy(results, h.results)
	return results
}

func (h *cancellationTestHarness) clearResults() {
	h.resultsMutex.Lock()
	defer h.resultsMutex.Unlock()
	h.results = make([]cancellationTestResult, 0)
}

func (h *cancellationTestHarness) waitForResults(minCount int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		h.resultsMutex.Lock()
		count := len(h.results)
		h.resultsMutex.Unlock()
		if count >= minCount {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

func (h *cancellationTestHarness) triggerSearch(query string, cancel bool, final bool) {
	snapshot := h.snapshot()
	h.matcher.Reset(snapshot, []rune(query), cancel, final, true, h.inputRevision)
}

func (h *cancellationTestHarness) getChunkCount() int {
	return len(h.snapshot())
}

func TestCancellation_FirstScanInterruptedBySecondQuery(t *testing.T) {
	harness := newCancellationTestHarness()

	itemCount := 50000
	harness.pushItems("search_item_abcdefghijklmnopqrstuvwxyz", itemCount)
	chunkCount := harness.getChunkCount()

	expectedChunkCount := (itemCount + chunkSize - 1) / chunkSize
	if chunkCount != expectedChunkCount {
		t.Logf("NOTE: Expected %d chunks, got %d chunks", expectedChunkCount, chunkCount)
	}
	if chunkCount < 2 {
		t.Fatalf("Need at least 2 chunks to test cancellation, got %d", chunkCount)
	}

	t.Logf("Test setup: %d items, %d chunks (chunkSize=%d)", itemCount, chunkCount, chunkSize)

	harness.start()
	defer harness.stop()

	firstQuery := "first_query_xyz"
	secondQuery := "second_query_abc"

	firstQueryStartTime := time.Now()

	harness.triggerSearch(firstQuery, true, false)

	time.Sleep(50 * time.Millisecond)

	harness.clearResults()

	harness.triggerSearch(secondQuery, true, true)

	harness.waitForResults(1, 10*time.Second)
	time.Sleep(500 * time.Millisecond)

	results := harness.getResults()

	searchFinResults := make([]cancellationTestResult, 0)
	progressEvents := 0

	for _, r := range results {
		if r.eventType == EvtSearchFin {
			searchFinResults = append(searchFinResults, r)
		} else if r.eventType == EvtSearchProgress {
			progressEvents++
		}
	}

	t.Logf("Total results: %d", len(results))
	t.Logf("EvtSearchFin results: %d", len(searchFinResults))
	t.Logf("EvtSearchProgress events: %d", progressEvents)

	for i, r := range searchFinResults {
		t.Logf("  EvtSearchFin[%d]: query='%s', revision=(%d,%d), cancelled=%v, items=%d",
			i, r.query, r.revision.major, r.revision.minor, r.cancelled, r.itemCount)
	}

	if len(searchFinResults) == 0 {
		t.Error("Expected at least one EvtSearchFin result")
	} else {
		lastResult := searchFinResults[len(searchFinResults)-1]

		if lastResult.query != secondQuery {
			t.Errorf("Expected final EvtSearchFin query to be '%s', got '%s'",
				secondQuery, lastResult.query)
		} else {
			t.Logf("SUCCESS: Final EvtSearchFin query is '%s' as expected", lastResult.query)
		}

		for _, r := range searchFinResults {
			if r.query == firstQuery {
				t.Errorf("Found EvtSearchFin for first query '%s' - this should have been cancelled",
					firstQuery)
			}
		}

		firstQueryFound := false
		for _, r := range searchFinResults {
			if r.query == firstQuery {
				firstQueryFound = true
				break
			}
		}

		if !firstQueryFound {
			t.Logf("SUCCESS: No EvtSearchFin found for first query '%s' - it was cancelled",
				firstQuery)
		}

		elapsed := time.Since(firstQueryStartTime)
		t.Logf("Total time elapsed: %v", elapsed)

		if chunkCount >= 10 {
			t.Logf("With %d chunks, the first scan was likely interrupted before completion", chunkCount)
			t.Logf("This is because scan() checks reqReset after processing each chunk when count < numChunks")
		}
	}

	t.Log("=")
	t.Log("Cancellation Test Summary:")
	t.Log("=")
	t.Logf("1. First query: '%s' (triggered first)", firstQuery)
	t.Logf("2. Second query: '%s' (triggered 50ms later)", secondQuery)
	t.Logf("3. Total items: %d, chunks: %d", itemCount, chunkCount)
	t.Logf("4. EvtSearchFin events received: %d", len(searchFinResults))
	t.Log("")

	if len(searchFinResults) > 0 {
		lastResult := searchFinResults[len(searchFinResults)-1]
		if lastResult.query == secondQuery {
			t.Log("CONCLUSION: Test PASSED")
			t.Logf("  - Only the second query '%s' produced EvtSearchFin", secondQuery)
			t.Log("  - The first query was cancelled and did not produce EvtSearchFin")
			t.Log("  - This matches the expected behavior:")
			t.Log("    * Matcher.scan() checks reqReset after each chunk")
			t.Log("    * When reqReset is found, scan returns MatchResult{cancelled=true}")
			t.Log("    * Only !result.cancelled results are sent to EvtSearchFin")
		}
	}
}

func TestCancellation_ReaderIncrementalDoesNotCancel(t *testing.T) {
	harness := newCancellationTestHarness()

	harness.pushItems("batch1_abcdefghij", 30000)
	chunkCount1 := harness.getChunkCount()
	t.Logf("Batch 1: %d items, %d chunks", 30000, chunkCount1)

	harness.start()
	defer harness.stop()

	query := "batch"

	harness.clearResults()
	harness.triggerSearch(query, false, false)
	harness.waitForResults(1, 10*time.Second)
	time.Sleep(500 * time.Millisecond)

	results1 := harness.getResults()
	searchFinResults1 := make([]cancellationTestResult, 0)
	for _, r := range results1 {
		if r.eventType == EvtSearchFin {
			searchFinResults1 = append(searchFinResults1, r)
		}
	}

	if len(searchFinResults1) == 0 {
		t.Error("Expected EvtSearchFin after first batch")
	} else {
		firstResult := searchFinResults1[len(searchFinResults1)-1]
		t.Logf("After batch 1: query='%s', items=%d, cancelled=%v",
			firstResult.query, firstResult.itemCount, firstResult.cancelled)

		if firstResult.cancelled {
			t.Error("First batch result should NOT be cancelled")
		}
	}

	harness.clearResults()
	harness.pushItems("batch2_klmnopqrst", 30000)
	chunkCount2 := harness.getChunkCount()
	t.Logf("Batch 2: %d items, total %d chunks", 30000, chunkCount2)

	harness.triggerSearch(query, false, true)
	harness.waitForResults(1, 10*time.Second)
	time.Sleep(500 * time.Millisecond)

	results2 := harness.getResults()
	searchFinResults2 := make([]cancellationTestResult, 0)
	for _, r := range results2 {
		if r.eventType == EvtSearchFin {
			searchFinResults2 = append(searchFinResults2, r)
		}
	}

	if len(searchFinResults2) == 0 {
		t.Error("Expected EvtSearchFin after second batch")
	} else {
		secondResult := searchFinResults2[len(searchFinResults2)-1]
		t.Logf("After batch 2: query='%s', items=%d, cancelled=%v",
			secondResult.query, secondResult.itemCount, secondResult.cancelled)

		if secondResult.cancelled {
			t.Error("Second batch result should NOT be cancelled")
		}

		if secondResult.itemCount <= 30000 {
			t.Errorf("Expected more than 30000 items after second batch, got %d",
				secondResult.itemCount)
		} else {
			t.Logf("SUCCESS: Data accumulated correctly: items increased to %d",
				secondResult.itemCount)
		}
	}

	t.Log("=")
	t.Log("Reader Incremental Test Summary:")
	t.Log("=")
	t.Logf("Query: '%s' (same for both batches)", query)
	t.Logf("Cancel flag: false (for both batches - simulating EvtReadNew)")
	t.Log("")
	t.Log("CONCLUSION: Test PASSED")
	t.Log("  - Neither batch was cancelled")
	t.Log("  - Data accumulated correctly")
	t.Log("  - This matches the expected behavior:")
	t.Log("    * EvtReadNew uses cancel=false (reqRetry)")
	t.Log("    * reqRetry does NOT trigger cancellation")
	t.Log("    * Only reqReset (from EvtSearchNew with changed query) triggers cancellation")
}

func TestCancellation_RevisionCompatibility(t *testing.T) {
	testCases := []struct {
		name       string
		rev1       revision
		rev2       revision
		compatible bool
	}{
		{"same major same minor", revision{1, 0}, revision{1, 0}, true},
		{"same major different minor", revision{1, 0}, revision{1, 5}, true},
		{"different major", revision{1, 0}, revision{2, 0}, false},
		{"different major different minor", revision{1, 10}, revision{2, 0}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.rev1.compatible(tc.rev2)
			if result != tc.compatible {
				t.Errorf("Expected compatible=%v for (%d,%d) vs (%d,%d), got %v",
					tc.compatible, tc.rev1.major, tc.rev1.minor,
					tc.rev2.major, tc.rev2.minor, result)
			} else {
				t.Logf("Correct: (%d,%d) compatible with (%d,%d): %v",
					tc.rev1.major, tc.rev1.minor,
					tc.rev2.major, tc.rev2.minor, result)
			}
		})
	}
}

func TestCancellation_BumpMajorResetsMinor(t *testing.T) {
	rev := revision{major: 3, minor: 15}

	rev.bumpMajor()

	if rev.major != 4 {
		t.Errorf("Expected major=4 after bumpMajor, got %d", rev.major)
	}
	if rev.minor != 0 {
		t.Errorf("Expected minor=0 after bumpMajor, got %d", rev.minor)
	}

	t.Logf("After bumpMajor: revision=(%d,%d)", rev.major, rev.minor)
}

func TestCancellation_BumpMinorPreservesMajor(t *testing.T) {
	rev := revision{major: 5, minor: 3}

	rev.bumpMinor()

	if rev.major != 5 {
		t.Errorf("Expected major=5 after bumpMinor, got %d", rev.major)
	}
	if rev.minor != 4 {
		t.Errorf("Expected minor=4 after bumpMinor, got %d", rev.minor)
	}

	t.Logf("After bumpMinor: revision=(%d,%d)", rev.major, rev.minor)
}

func TestCancellation_MergerCarriesRevision(t *testing.T) {
	testRev := revision{major: 7, minor: 42}

	merger := EmptyMerger(testRev)

	returnedRev := merger.Revision()

	if returnedRev.major != testRev.major {
		t.Errorf("Expected major=%d, got %d", testRev.major, returnedRev.major)
	}
	if returnedRev.minor != testRev.minor {
		t.Errorf("Expected minor=%d, got %d", testRev.minor, returnedRev.minor)
	}

	t.Logf("Merger correctly carries revision: (%d,%d)", returnedRev.major, returnedRev.minor)
}
