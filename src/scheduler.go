package fzf

import (
	"github.com/junegunn/fzf/src/util"
)

type schedulerEvent struct {
	evtType util.EventType
	value   interface{}
}

type schedulerParams struct {
	cancel   bool
	final    bool
	sort     bool
	revision revision
	query    string
}

type schedulerState struct {
	reading          bool
	sort             bool
	snapshotRevision revision
	inputRevision    revision
}

func newSchedulerState() *schedulerState {
	return &schedulerState{
		reading:          true,
		sort:             true,
		snapshotRevision: revision{major: 1, minor: 0},
		inputRevision:    revision{major: 1, minor: 0},
	}
}

func (s *schedulerState) updateReading(evtType util.EventType) {
	s.reading = s.reading && evtType == EvtReadNew
}

func (s *schedulerState) setReading(reading bool) {
	s.reading = reading
}

func (s *schedulerState) setSort(sort bool) {
	s.sort = sort
}

func (s *schedulerState) setSnapshotRevision(rev revision) {
	s.snapshotRevision = rev
}

func (s *schedulerState) paramsForReadEvent(evtType util.EventType) schedulerParams {
	s.updateReading(evtType)
	return schedulerParams{
		cancel:   false,
		final:    !s.reading,
		sort:     s.sort,
		revision: s.snapshotRevision,
		query:    "",
	}
}

func (s *schedulerState) paramsForSearchEvent(req searchRequest, currentQuery string) schedulerParams {
	if req.sort {
		s.sort = req.sort
	}
	return schedulerParams{
		cancel:   true,
		final:    !s.reading,
		sort:     s.sort,
		revision: s.snapshotRevision,
		query:    currentQuery,
	}
}

func (s *schedulerState) handleReload(command string) {
	s.inputRevision.bumpMajor()
	s.snapshotRevision = s.inputRevision
	s.reading = true
}

func calcReadParams(reading bool, sort bool, revision revision, query string) schedulerParams {
	return schedulerParams{
		cancel:   false,
		final:    !reading,
		sort:     sort,
		revision: revision,
		query:    query,
	}
}

func calcSearchParams(reading bool, sort bool, revision revision, query string) schedulerParams {
	return schedulerParams{
		cancel:   true,
		final:    !reading,
		sort:     sort,
		revision: revision,
		query:    query,
	}
}

func calcUpdateReading(currentReading bool, evtType util.EventType) bool {
	return currentReading && evtType == EvtReadNew
}
