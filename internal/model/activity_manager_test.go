//go:build unit

package model

import (
	"testing"
)

func TestDependentActivityQueue(t *testing.T) {
	aqm := NewActivityQueueManager()
	if !aqm.IsDependentActivitiesQueueEmpty() {
		t.Error("Queue should be empty initially")
	}
	aqm.AddDependentActivity(nil, "Dep1", nil)
	aqm.AddDependentActivity(nil, "Dep2", nil)
	if aqm.GetDependentActivitiesCount() != 2 {
		t.Errorf("Expected 2 dependent activities, got %d", aqm.GetDependentActivitiesCount())
	}
	item, ok := aqm.GetNextDependentActivity()
	if !ok || item.ActivityName != "Dep1" {
		t.Error("Next dependent activity should be Dep1")
	}
	item, ok = aqm.DequeueDependentActivity()
	if !ok || item.ActivityName != "Dep1" {
		t.Error("Dequeued activity should be Dep1")
	}
	if aqm.GetDependentActivitiesCount() != 1 {
		t.Error("Expected 1 dependent activity after dequeue")
	}
	aqm.DequeueDependentActivity()
	if !aqm.IsDependentActivitiesQueueEmpty() {
		t.Error("Queue should be empty after dequeuing all")
	}
}

func TestIndependentActivityManagement(t *testing.T) {
	aqm := NewActivityQueueManager()
	aqm.AddIndependentActivity(nil, "Ind1", nil, "future1")
	aqm.AddIndependentActivity(nil, "Ind2", nil, "future2")
	if aqm.GetIndependentActivitiesCount() != 2 {
		t.Errorf("Expected 2 independent activities, got %d", aqm.GetIndependentActivitiesCount())
	}
	info, ok := aqm.GetIndependentActivityInfo("Ind1")
	if !ok || info.ActivityName != "Ind1" {
		t.Error("Should retrieve Ind1 info")
	}
	future, ok := aqm.GetIndependentActivityFuture("Ind2")
	if !ok || future != "future2" {
		t.Error("Should retrieve Ind2 future")
	}
	aqm.RemoveIndependentActivity("Ind1")
	if aqm.GetIndependentActivitiesCount() != 1 {
		t.Error("Expected 1 independent activity after removal")
	}
}

func TestBulkAddIndependentActivities(t *testing.T) {
	aqm := NewActivityQueueManager()
	activities := []IndependentActivityItem{
		{ActivityName: "Bulk1"},
		{ActivityName: "Bulk2"},
	}
	futures := []*IndependentActivityFuture{
		{ActivityName: "Bulk1", Future: "f1"},
		{ActivityName: "Bulk2", Future: "f2"},
	}
	aqm.AddIndependentActivitiesBulk(activities, futures)
	if aqm.GetIndependentActivitiesCount() != 2 {
		t.Error("Bulk add failed")
	}
}

func TestCanWorkflowClose(t *testing.T) {
	aqm := NewActivityQueueManager()
	if !aqm.CanWorkflowClose() {
		t.Error("Workflow should be closable when queues are empty")
	}
	aqm.AddDependentActivity(nil, "Dep", nil)
	if aqm.CanWorkflowClose() {
		t.Error("Workflow should not be closable with dependent activities")
	}
	aqm.DequeueDependentActivity()
	aqm.AddIndependentActivity(nil, "Ind", nil, "future")
	if aqm.CanWorkflowClose() {
		t.Error("Workflow should not be closable with independent activities")
	}
	aqm.RemoveIndependentActivity("Ind")
	if !aqm.CanWorkflowClose() {
		t.Error("Workflow should be closable after clearing activities")
	}
}
