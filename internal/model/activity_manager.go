package model

import (
	"time"
)

// DependentActivityItem represents an activity that needs to be executed in sequence
type DependentActivityItem struct {
	ActivityFunc interface{} `json:"-"`             // Activity function reference
	ActivityName string      `json:"activity_name"` // Name of the activity function
	Params       interface{} `json:"params"`        // Parameters required to execute the activity
}

// IndependentActivityFuture represents a future for an independently running activity
type IndependentActivityFuture struct {
	Future       interface{} `json:"-"`             // The workflow.Future object (stored as interface{}, managed by workflow code)
	ActivityName string      `json:"activity_name"` // Name of the activity
	StartTime    time.Time   `json:"start_time"`    // When the activity was started
}

// IndependentActivityItem represents an independent activity that needs to be executed with its parameters
type IndependentActivityItem struct {
	ActivityFunc interface{} `json:"-"`             // Activity function reference
	ActivityName string      `json:"activity_name"` // Name of the activity function
	Params       interface{} `json:"params"`        // Parameters required to execute the activity
	StartTime    time.Time   `json:"start_time"`    // When the activity was started
}

// ActivityQueueManager handles the management of dependent and independent activities within the workflow state
type ActivityQueueManager struct {
	// Activity execution state
	DependentActivitiesQueue   []DependentActivityItem      `json:"dependent_activities_queue"`   // Queue of dependent activities to execute
	CurrentDependentFuture     interface{}                  `json:"-"`                            // Current running dependent activity future
	IndependentActivities      []IndependentActivityItem    `json:"independent_activities"`       // Independent activities information
	IndependentActivityFutures []*IndependentActivityFuture `json:"independent_activity_futures"` // List of futures for independent activities
}

// NewActivityQueueManager creates a new activity queue manager with empty queues
func NewActivityQueueManager() *ActivityQueueManager {
	return &ActivityQueueManager{
		DependentActivitiesQueue:   make([]DependentActivityItem, 0),
		IndependentActivities:      make([]IndependentActivityItem, 0),
		IndependentActivityFutures: make([]*IndependentActivityFuture, 0),
	}
}

// Activity Queue Management Methods for BillWorkflowState

// AddDependentActivity adds an activity to the dependent activities queue
func (aqm *ActivityQueueManager) AddDependentActivity(activityFunc interface{}, activityName string, params interface{}) {
	item := DependentActivityItem{
		ActivityFunc: activityFunc,
		ActivityName: activityName,
		Params:       params,
	}
	aqm.DependentActivitiesQueue = append(aqm.DependentActivitiesQueue, item)
}

// DequeueDependentActivity removes and returns the first dependent activity from the queue
func (aqm *ActivityQueueManager) DequeueDependentActivity() (DependentActivityItem, bool) {
	if len(aqm.DependentActivitiesQueue) == 0 {
		return DependentActivityItem{}, false
	}

	item := aqm.DependentActivitiesQueue[0]
	aqm.DependentActivitiesQueue = aqm.DependentActivitiesQueue[1:]

	return item, true
}

// GetNextDependentActivity returns the next dependent activity without removing it from the queue
func (aqm *ActivityQueueManager) GetNextDependentActivity() (DependentActivityItem, bool) {
	if len(aqm.DependentActivitiesQueue) == 0 {
		return DependentActivityItem{}, false
	}
	return aqm.DependentActivitiesQueue[0], true
}

// IsDependentActivitiesQueueEmpty checks if the dependent activities queue is empty
func (aqm *ActivityQueueManager) IsDependentActivitiesQueueEmpty() bool {
	return len(aqm.DependentActivitiesQueue) == 0
}

// GetDependentActivitiesCount returns the number of dependent activities in the queue
func (aqm *ActivityQueueManager) GetDependentActivitiesCount() int {
	return len(aqm.DependentActivitiesQueue)
}

// AddIndependentActivity adds an independent activity and its future to the activity queue manager
func (aqm *ActivityQueueManager) AddIndependentActivity(activityFunc interface{}, activityName string, params interface{}, future interface{}, startTime time.Time) {
	// Add activity information
	activityItem := IndependentActivityItem{
		ActivityFunc: activityFunc,
		ActivityName: activityName,
		Params:       params,
		StartTime:    startTime,
	}
	aqm.IndependentActivities = append(aqm.IndependentActivities, activityItem)

	// Add future
	futureItem := &IndependentActivityFuture{
		Future:       future,
		ActivityName: activityName,
		StartTime:    startTime,
	}
	aqm.IndependentActivityFutures = append(aqm.IndependentActivityFutures, futureItem)
}

// AddIndependentActivityFuture adds a future for an independently running activity
func (aqm *ActivityQueueManager) AddIndependentActivityFuture(future interface{}, activityName string, startTime time.Time) {
	item := &IndependentActivityFuture{
		Future:       future,
		ActivityName: activityName,
		StartTime:    startTime,
	}
	aqm.IndependentActivityFutures = append(aqm.IndependentActivityFutures, item)
}

// RemoveIndependentActivityFuture removes a completed independent activity future
func (aqm *ActivityQueueManager) RemoveIndependentActivityFuture(index int) {
	if index >= 0 && index < len(aqm.IndependentActivityFutures) {
		aqm.IndependentActivityFutures = append(
			aqm.IndependentActivityFutures[:index],
			aqm.IndependentActivityFutures[index+1:]...,
		)
	}
}

// CleanupCompletedIndependentActivities removes all completed independent activity futures
func (aqm *ActivityQueueManager) CleanupCompletedIndependentActivities() int {
	// Note: In actual workflow code, this would check future.IsReady()
	// For now, this is a placeholder that would be called after futures are checked
	initialCount := len(aqm.IndependentActivityFutures)
	// TODO: Implement actual future checking in workflow.go

	// Return number of activities that were cleaned up
	return initialCount - len(aqm.IndependentActivityFutures)
}

// AreAllIndependentActivitiesComplete checks if all independent activity futures have completed
func (aqm *ActivityQueueManager) AreAllIndependentActivitiesComplete() bool {
	// Note: In actual workflow code, this would check each future.IsReady()
	// For now, return true if no pending futures (placeholder logic)
	return len(aqm.IndependentActivityFutures) == 0
}

// GetIndependentActivitiesCount returns the number of independent activities currently running
func (aqm *ActivityQueueManager) GetIndependentActivitiesCount() int {
	return len(aqm.IndependentActivityFutures)
}

// GetIndependentActivityInfo returns the activity information for independent activities
func (aqm *ActivityQueueManager) GetIndependentActivityInfo(activityName string) (IndependentActivityItem, bool) {
	for _, activity := range aqm.IndependentActivities {
		if activity.ActivityName == activityName {
			return activity, true
		}
	}
	return IndependentActivityItem{}, false
}

// GetIndependentActivityFuture returns the future for a specific independent activity
func (aqm *ActivityQueueManager) GetIndependentActivityFuture(activityName string) (interface{}, bool) {
	for _, futureItem := range aqm.IndependentActivityFutures {
		if futureItem.ActivityName == activityName {
			return futureItem.Future, true
		}
	}
	return nil, false
}

// RemoveIndependentActivity removes both the activity info and future for a completed activity
func (aqm *ActivityQueueManager) RemoveIndependentActivity(activityName string) {
	// Remove from activities list
	for i, activity := range aqm.IndependentActivities {
		if activity.ActivityName == activityName {
			aqm.IndependentActivities = append(
				aqm.IndependentActivities[:i],
				aqm.IndependentActivities[i+1:]...,
			)
			break
		}
	}

	// Remove from futures list
	for i, futureItem := range aqm.IndependentActivityFutures {
		if futureItem.ActivityName == activityName {
			aqm.IndependentActivityFutures = append(
				aqm.IndependentActivityFutures[:i],
				aqm.IndependentActivityFutures[i+1:]...,
			)
			break
		}
	}
}

// AddIndependentActivitiesBulk adds multiple independent activities and their futures at once
// This is used for bulk execution of truly independent activities
func (aqm *ActivityQueueManager) AddIndependentActivitiesBulk(activities []IndependentActivityItem, futures []*IndependentActivityFuture) {
	for i, activity := range activities {
		// Store activity information
		aqm.IndependentActivities = append(aqm.IndependentActivities, activity)

		// Store future
		if i < len(futures) {
			aqm.IndependentActivityFutures = append(aqm.IndependentActivityFutures, futures[i])
		}
	}
}

// CanWorkflowClose checks if all workflow closure conditions are met:
// 1. Dependent activities queue is empty
// 2. All independent activity futures indicate completion
func (aqm *ActivityQueueManager) CanWorkflowClose() bool {
	return aqm.IsDependentActivitiesQueueEmpty() && aqm.AreAllIndependentActivitiesComplete()
}
