package fzf

import (
	"reflect"
	"testing"
)

// TestPlanReaderInput 测试 Reader 输入场景的决策
func TestPlanReaderInput(t *testing.T) {
	// 测试场景 1: reading=true, sort=true
	t.Run("reading=true, sort=true", func(t *testing.T) {
		plan := PlanReaderInput(true, true)

		// 验证 cancel 决策
		if plan.Cancel != false {
			t.Errorf("Expected Cancel=false, got %v", plan.Cancel)
		}

		// 验证 final 决策
		if plan.Final != false {
			t.Errorf("Expected Final=false (when reading=true), got %v", plan.Final)
		}

		// 验证 sort 决策
		if plan.Sort != true {
			t.Errorf("Expected Sort=true, got %v", plan.Sort)
		}

		// 验证 reader action 决策
		if plan.ReaderAction != ReaderActionNone {
			t.Errorf("Expected ReaderAction=ReaderActionNone, got %v", plan.ReaderAction)
		}

		// 验证 revision action 决策
		expectedRevisionActions := []RevisionAction{RevisionActionBumpMinorIfSnapshotChanged}
		if !reflect.DeepEqual(plan.RevisionActions, expectedRevisionActions) {
			t.Errorf("Expected RevisionActions=%v, got %v", expectedRevisionActions, plan.RevisionActions)
		}

		// 验证 should search condition
		if plan.ShouldSearchCondition != ShouldSearchIfNotUseSnapshotOrReadFin {
			t.Errorf("Expected ShouldSearchCondition=ShouldSearchIfNotUseSnapshotOrReadFin, got %v", plan.ShouldSearchCondition)
		}

		// 验证 snapshot revision source
		if plan.SnapshotRevisionSource != SnapshotRevisionSourceCurrentInputRevision {
			t.Errorf("Expected SnapshotRevisionSource=SnapshotRevisionSourceCurrentInputRevision, got %v", plan.SnapshotRevisionSource)
		}

		// 验证 should set delay false
		if plan.ShouldSetDelayFalse != false {
			t.Errorf("Expected ShouldSetDelayFalse=false, got %v", plan.ShouldSetDelayFalse)
		}

		// 验证 should break if not changed
		if plan.ShouldBreakIfNotChanged != false {
			t.Errorf("Expected ShouldBreakIfNotChanged=false, got %v", plan.ShouldBreakIfNotChanged)
		}
	})

	// 测试场景 2: reading=false, sort=true
	t.Run("reading=false, sort=true", func(t *testing.T) {
		plan := PlanReaderInput(false, true)

		// 验证 cancel 决策
		if plan.Cancel != false {
			t.Errorf("Expected Cancel=false, got %v", plan.Cancel)
		}

		// 验证 final 决策
		if plan.Final != true {
			t.Errorf("Expected Final=true (when reading=false), got %v", plan.Final)
		}

		// 验证 sort 决策
		if plan.Sort != true {
			t.Errorf("Expected Sort=true, got %v", plan.Sort)
		}

		// 验证 reader action 决策
		if plan.ReaderAction != ReaderActionNone {
			t.Errorf("Expected ReaderAction=ReaderActionNone, got %v", plan.ReaderAction)
		}

		// 验证 revision action 决策
		expectedRevisionActions := []RevisionAction{RevisionActionBumpMinorIfSnapshotChanged}
		if !reflect.DeepEqual(plan.RevisionActions, expectedRevisionActions) {
			t.Errorf("Expected RevisionActions=%v, got %v", expectedRevisionActions, plan.RevisionActions)
		}

		// 验证 should search condition
		if plan.ShouldSearchCondition != ShouldSearchIfNotUseSnapshotOrReadFin {
			t.Errorf("Expected ShouldSearchCondition=ShouldSearchIfNotUseSnapshotOrReadFin, got %v", plan.ShouldSearchCondition)
		}

		// 验证 snapshot revision source
		if plan.SnapshotRevisionSource != SnapshotRevisionSourceCurrentInputRevision {
			t.Errorf("Expected SnapshotRevisionSource=SnapshotRevisionSourceCurrentInputRevision, got %v", plan.SnapshotRevisionSource)
		}

		// 验证 should set delay false
		if plan.ShouldSetDelayFalse != false {
			t.Errorf("Expected ShouldSetDelayFalse=false, got %v", plan.ShouldSetDelayFalse)
		}

		// 验证 should break if not changed
		if plan.ShouldBreakIfNotChanged != false {
			t.Errorf("Expected ShouldBreakIfNotChanged=false, got %v", plan.ShouldBreakIfNotChanged)
		}
	})

	// 测试场景 3: reading=true, sort=false
	t.Run("reading=true, sort=false", func(t *testing.T) {
		plan := PlanReaderInput(true, false)

		// 验证 cancel 决策
		if plan.Cancel != false {
			t.Errorf("Expected Cancel=false, got %v", plan.Cancel)
		}

		// 验证 final 决策
		if plan.Final != false {
			t.Errorf("Expected Final=false (when reading=true), got %v", plan.Final)
		}

		// 验证 sort 决策
		if plan.Sort != false {
			t.Errorf("Expected Sort=false, got %v", plan.Sort)
		}

		// 验证 reader action 决策
		if plan.ReaderAction != ReaderActionNone {
			t.Errorf("Expected ReaderAction=ReaderActionNone, got %v", plan.ReaderAction)
		}

		// 验证 revision action 决策
		expectedRevisionActions := []RevisionAction{RevisionActionBumpMinorIfSnapshotChanged}
		if !reflect.DeepEqual(plan.RevisionActions, expectedRevisionActions) {
			t.Errorf("Expected RevisionActions=%v, got %v", expectedRevisionActions, plan.RevisionActions)
		}

		// 验证 should search condition
		if plan.ShouldSearchCondition != ShouldSearchIfNotUseSnapshotOrReadFin {
			t.Errorf("Expected ShouldSearchCondition=ShouldSearchIfNotUseSnapshotOrReadFin, got %v", plan.ShouldSearchCondition)
		}

		// 验证 snapshot revision source
		if plan.SnapshotRevisionSource != SnapshotRevisionSourceCurrentInputRevision {
			t.Errorf("Expected SnapshotRevisionSource=SnapshotRevisionSourceCurrentInputRevision, got %v", plan.SnapshotRevisionSource)
		}

		// 验证 should set delay false
		if plan.ShouldSetDelayFalse != false {
			t.Errorf("Expected ShouldSetDelayFalse=false, got %v", plan.ShouldSetDelayFalse)
		}

		// 验证 should break if not changed
		if plan.ShouldBreakIfNotChanged != false {
			t.Errorf("Expected ShouldBreakIfNotChanged=false, got %v", plan.ShouldBreakIfNotChanged)
		}
	})
}

// TestPlanUserQuery 测试用户 Query 输入场景的决策
func TestPlanUserQuery(t *testing.T) {
	// 测试场景 1: reading=true, sort=true
	t.Run("reading=true, sort=true", func(t *testing.T) {
		plan := PlanUserQuery(true, true)

		// 验证 cancel 决策
		if plan.Cancel != true {
			t.Errorf("Expected Cancel=true, got %v", plan.Cancel)
		}

		// 验证 final 决策
		if plan.Final != false {
			t.Errorf("Expected Final=false (when reading=true), got %v", plan.Final)
		}

		// 验证 sort 决策
		if plan.Sort != true {
			t.Errorf("Expected Sort=true, got %v", plan.Sort)
		}

		// 验证 reader action 决策
		if plan.ReaderAction != ReaderActionNone {
			t.Errorf("Expected ReaderAction=ReaderActionNone, got %v", plan.ReaderAction)
		}

		// 验证 revision action 决策
		expectedRevisionActions := []RevisionAction{RevisionActionBumpMinorIfSnapshotChanged, RevisionActionBumpMinorIfOptionsChanged}
		if !reflect.DeepEqual(plan.RevisionActions, expectedRevisionActions) {
			t.Errorf("Expected RevisionActions=%v, got %v", expectedRevisionActions, plan.RevisionActions)
		}

		// 验证 should search condition
		if plan.ShouldSearchCondition != ShouldSearchIfChanged {
			t.Errorf("Expected ShouldSearchCondition=ShouldSearchIfChanged, got %v", plan.ShouldSearchCondition)
		}

		// 验证 snapshot revision source
		if plan.SnapshotRevisionSource != SnapshotRevisionSourceCurrentInputRevision {
			t.Errorf("Expected SnapshotRevisionSource=SnapshotRevisionSourceCurrentInputRevision, got %v", plan.SnapshotRevisionSource)
		}

		// 验证 should set delay false
		if plan.ShouldSetDelayFalse != true {
			t.Errorf("Expected ShouldSetDelayFalse=true, got %v", plan.ShouldSetDelayFalse)
		}

		// 验证 should break if not changed
		if plan.ShouldBreakIfNotChanged != true {
			t.Errorf("Expected ShouldBreakIfNotChanged=true, got %v", plan.ShouldBreakIfNotChanged)
		}
	})

	// 测试场景 2: reading=false, sort=true
	t.Run("reading=false, sort=true", func(t *testing.T) {
		plan := PlanUserQuery(false, true)

		// 验证 cancel 决策
		if plan.Cancel != true {
			t.Errorf("Expected Cancel=true, got %v", plan.Cancel)
		}

		// 验证 final 决策
		if plan.Final != true {
			t.Errorf("Expected Final=true (when reading=false), got %v", plan.Final)
		}

		// 验证 sort 决策
		if plan.Sort != true {
			t.Errorf("Expected Sort=true, got %v", plan.Sort)
		}

		// 验证 reader action 决策
		if plan.ReaderAction != ReaderActionNone {
			t.Errorf("Expected ReaderAction=ReaderActionNone, got %v", plan.ReaderAction)
		}

		// 验证 revision action 决策
		expectedRevisionActions := []RevisionAction{RevisionActionBumpMinorIfSnapshotChanged, RevisionActionBumpMinorIfOptionsChanged}
		if !reflect.DeepEqual(plan.RevisionActions, expectedRevisionActions) {
			t.Errorf("Expected RevisionActions=%v, got %v", expectedRevisionActions, plan.RevisionActions)
		}

		// 验证 should search condition
		if plan.ShouldSearchCondition != ShouldSearchIfChanged {
			t.Errorf("Expected ShouldSearchCondition=ShouldSearchIfChanged, got %v", plan.ShouldSearchCondition)
		}

		// 验证 snapshot revision source
		if plan.SnapshotRevisionSource != SnapshotRevisionSourceCurrentInputRevision {
			t.Errorf("Expected SnapshotRevisionSource=SnapshotRevisionSourceCurrentInputRevision, got %v", plan.SnapshotRevisionSource)
		}

		// 验证 should set delay false
		if plan.ShouldSetDelayFalse != true {
			t.Errorf("Expected ShouldSetDelayFalse=true, got %v", plan.ShouldSetDelayFalse)
		}

		// 验证 should break if not changed
		if plan.ShouldBreakIfNotChanged != true {
			t.Errorf("Expected ShouldBreakIfNotChanged=true, got %v", plan.ShouldBreakIfNotChanged)
		}
	})
}

// TestPlanReload 测试 Reload 场景的决策
func TestPlanReload(t *testing.T) {
	// 测试场景 1: reading=true, sort=true (应该 terminate 并排队)
	t.Run("reading=true, sort=true (terminate and queue)", func(t *testing.T) {
		plan := PlanReload(true, true)

		// 验证 cancel 决策
		if plan.Cancel != true {
			t.Errorf("Expected Cancel=true, got %v", plan.Cancel)
		}

		// 验证 final 决策
		if plan.Final != false {
			t.Errorf("Expected Final=false (when reading=true), got %v", plan.Final)
		}

		// 验证 sort 决策
		if plan.Sort != true {
			t.Errorf("Expected Sort=true, got %v", plan.Sort)
		}

		// 验证 reader action 决策 (reading=true 时应该 terminate 并排队)
		if plan.ReaderAction != ReaderActionTerminateAndQueue {
			t.Errorf("Expected ReaderAction=ReaderActionTerminateAndQueue (when reading=true), got %v", plan.ReaderAction)
		}

		// 验证 revision action 决策
		expectedRevisionActions := []RevisionAction{RevisionActionBumpMajorOnRestart, RevisionActionBumpMinorIfSnapshotChanged, RevisionActionBumpMinorIfOptionsChanged}
		if !reflect.DeepEqual(plan.RevisionActions, expectedRevisionActions) {
			t.Errorf("Expected RevisionActions=%v, got %v", expectedRevisionActions, plan.RevisionActions)
		}

		// 验证 should search condition
		if plan.ShouldSearchCondition != ShouldSearchIfChanged {
			t.Errorf("Expected ShouldSearchCondition=ShouldSearchIfChanged, got %v", plan.ShouldSearchCondition)
		}

		// 验证 snapshot revision source
		if plan.SnapshotRevisionSource != SnapshotRevisionSourceCurrentInputRevision {
			t.Errorf("Expected SnapshotRevisionSource=SnapshotRevisionSourceCurrentInputRevision, got %v", plan.SnapshotRevisionSource)
		}

		// 验证 should set delay false
		if plan.ShouldSetDelayFalse != true {
			t.Errorf("Expected ShouldSetDelayFalse=true, got %v", plan.ShouldSetDelayFalse)
		}

		// 验证 should break if not changed
		if plan.ShouldBreakIfNotChanged != true {
			t.Errorf("Expected ShouldBreakIfNotChanged=true, got %v", plan.ShouldBreakIfNotChanged)
		}
	})

	// 测试场景 2: reading=false, sort=true (应该立即 restart)
	t.Run("reading=false, sort=true (restart immediately)", func(t *testing.T) {
		plan := PlanReload(false, true)

		// 验证 cancel 决策
		if plan.Cancel != true {
			t.Errorf("Expected Cancel=true, got %v", plan.Cancel)
		}

		// 验证 final 决策
		if plan.Final != true {
			t.Errorf("Expected Final=true (when reading=false), got %v", plan.Final)
		}

		// 验证 sort 决策
		if plan.Sort != true {
			t.Errorf("Expected Sort=true, got %v", plan.Sort)
		}

		// 验证 reader action 决策 (reading=false 时应该立即 restart)
		if plan.ReaderAction != ReaderActionRestart {
			t.Errorf("Expected ReaderAction=ReaderActionRestart (when reading=false), got %v", plan.ReaderAction)
		}

		// 验证 revision action 决策
		expectedRevisionActions := []RevisionAction{RevisionActionBumpMajorOnRestart, RevisionActionBumpMinorIfSnapshotChanged, RevisionActionBumpMinorIfOptionsChanged}
		if !reflect.DeepEqual(plan.RevisionActions, expectedRevisionActions) {
			t.Errorf("Expected RevisionActions=%v, got %v", expectedRevisionActions, plan.RevisionActions)
		}

		// 验证 should search condition
		if plan.ShouldSearchCondition != ShouldSearchIfChanged {
			t.Errorf("Expected ShouldSearchCondition=ShouldSearchIfChanged, got %v", plan.ShouldSearchCondition)
		}

		// 验证 snapshot revision source
		if plan.SnapshotRevisionSource != SnapshotRevisionSourceCurrentInputRevision {
			t.Errorf("Expected SnapshotRevisionSource=SnapshotRevisionSourceCurrentInputRevision, got %v", plan.SnapshotRevisionSource)
		}

		// 验证 should set delay false
		if plan.ShouldSetDelayFalse != true {
			t.Errorf("Expected ShouldSetDelayFalse=true, got %v", plan.ShouldSetDelayFalse)
		}

		// 验证 should break if not changed
		if plan.ShouldBreakIfNotChanged != true {
			t.Errorf("Expected ShouldBreakIfNotChanged=true, got %v", plan.ShouldBreakIfNotChanged)
		}
	})
}

// TestSearchPlanComparison 测试三种场景的决策差异
func TestSearchPlanComparison(t *testing.T) {
	// 测试相同参数下三种场景的决策差异
	reading := true
	sort := true

	readerPlan := PlanReaderInput(reading, sort)
	userQueryPlan := PlanUserQuery(reading, sort)
	reloadPlan := PlanReload(reading, sort)

	// 验证 cancel 决策差异
	t.Run("cancel decision comparison", func(t *testing.T) {
		if readerPlan.Cancel != false {
			t.Errorf("Reader input should have Cancel=false, got %v", readerPlan.Cancel)
		}
		if userQueryPlan.Cancel != true {
			t.Errorf("User query should have Cancel=true, got %v", userQueryPlan.Cancel)
		}
		if reloadPlan.Cancel != true {
			t.Errorf("Reload should have Cancel=true, got %v", reloadPlan.Cancel)
		}
	})

	// 验证 reader action 决策差异
	t.Run("reader action comparison", func(t *testing.T) {
		if readerPlan.ReaderAction != ReaderActionNone {
			t.Errorf("Reader input should have ReaderAction=ReaderActionNone, got %v", readerPlan.ReaderAction)
		}
		if userQueryPlan.ReaderAction != ReaderActionNone {
			t.Errorf("User query should have ReaderAction=ReaderActionNone, got %v", userQueryPlan.ReaderAction)
		}
		if reloadPlan.ReaderAction != ReaderActionTerminateAndQueue {
			t.Errorf("Reload (reading=true) should have ReaderAction=ReaderActionTerminateAndQueue, got %v", reloadPlan.ReaderAction)
		}
	})

	// 验证 revision action 决策差异
	t.Run("revision action comparison", func(t *testing.T) {
		// Reader input 只有 RevisionActionBumpMinorIfSnapshotChanged
		if len(readerPlan.RevisionActions) != 1 {
			t.Errorf("Reader input should have 1 revision action, got %v", len(readerPlan.RevisionActions))
		}
		if readerPlan.RevisionActions[0] != RevisionActionBumpMinorIfSnapshotChanged {
			t.Errorf("Reader input should have RevisionActionBumpMinorIfSnapshotChanged, got %v", readerPlan.RevisionActions[0])
		}

		// User query 有 RevisionActionBumpMinorIfSnapshotChanged 和 RevisionActionBumpMinorIfOptionsChanged
		if len(userQueryPlan.RevisionActions) != 2 {
			t.Errorf("User query should have 2 revision actions, got %v", len(userQueryPlan.RevisionActions))
		}

		// Reload 有 RevisionActionBumpMajorOnRestart、RevisionActionBumpMinorIfSnapshotChanged 和 RevisionActionBumpMinorIfOptionsChanged
		if len(reloadPlan.RevisionActions) != 3 {
			t.Errorf("Reload should have 3 revision actions, got %v", len(reloadPlan.RevisionActions))
		}
		if reloadPlan.RevisionActions[0] != RevisionActionBumpMajorOnRestart {
			t.Errorf("Reload should have RevisionActionBumpMajorOnRestart as first action, got %v", reloadPlan.RevisionActions[0])
		}
	})

	// 验证 should search condition 差异
	t.Run("should search condition comparison", func(t *testing.T) {
		if readerPlan.ShouldSearchCondition != ShouldSearchIfNotUseSnapshotOrReadFin {
			t.Errorf("Reader input should have ShouldSearchIfNotUseSnapshotOrReadFin, got %v", readerPlan.ShouldSearchCondition)
		}
		if userQueryPlan.ShouldSearchCondition != ShouldSearchIfChanged {
			t.Errorf("User query should have ShouldSearchIfChanged, got %v", userQueryPlan.ShouldSearchCondition)
		}
		if reloadPlan.ShouldSearchCondition != ShouldSearchIfChanged {
			t.Errorf("Reload should have ShouldSearchIfChanged, got %v", reloadPlan.ShouldSearchCondition)
		}
	})

	// 验证 should set delay false 差异
	t.Run("should set delay false comparison", func(t *testing.T) {
		if readerPlan.ShouldSetDelayFalse != false {
			t.Errorf("Reader input should have ShouldSetDelayFalse=false, got %v", readerPlan.ShouldSetDelayFalse)
		}
		if userQueryPlan.ShouldSetDelayFalse != true {
			t.Errorf("User query should have ShouldSetDelayFalse=true, got %v", userQueryPlan.ShouldSetDelayFalse)
		}
		if reloadPlan.ShouldSetDelayFalse != true {
			t.Errorf("Reload should have ShouldSetDelayFalse=true, got %v", reloadPlan.ShouldSetDelayFalse)
		}
	})

	// 验证 should break if not changed 差异
	t.Run("should break if not changed comparison", func(t *testing.T) {
		if readerPlan.ShouldBreakIfNotChanged != false {
			t.Errorf("Reader input should have ShouldBreakIfNotChanged=false, got %v", readerPlan.ShouldBreakIfNotChanged)
		}
		if userQueryPlan.ShouldBreakIfNotChanged != true {
			t.Errorf("User query should have ShouldBreakIfNotChanged=true, got %v", userQueryPlan.ShouldBreakIfNotChanged)
		}
		if reloadPlan.ShouldBreakIfNotChanged != true {
			t.Errorf("Reload should have ShouldBreakIfNotChanged=true, got %v", reloadPlan.ShouldBreakIfNotChanged)
		}
	})
}
