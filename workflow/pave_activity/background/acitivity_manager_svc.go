package background

import (
	"pave-bank-assignment/internal/model"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// ActivityService encapsulates the logic for executing and monitoring activities within workflows
type ActivityService struct{}

// NewActivityService creates a new instance of ActivityService
func NewActivityService() *ActivityService {
	return &ActivityService{}
}

// executeAndMonitorDependentActivities combines execution and monitoring of dependent activities
// It checks for activities to execute and sets up their future completion handlers
func (as *ActivityService) ExecuteAndMonitorDependentActivities(ctx workflow.Context, workflowState *model.BillWorkflowState, selector workflow.Selector) error {
	logger := workflow.GetLogger(ctx)

	// Only start a new activity if there isn't one currently running
	if workflowState.ActivityManager.CurrentDependentFuture != nil {
		logger.Info("Cannot start new dependent activity - one is already running")
		return nil // Wait for current activity to complete
	}

	// Check if there are dependent activities to execute
	if workflowState.IsDependentActivitiesQueueEmpty() {
		logger.Info("No dependent activities to execute - queue is empty")
		return nil // No activities to execute
	}

	// Get the next activity from the queue
	activity, ok := workflowState.GetNextDependentActivity()
	if !ok {
		return nil // No activity available
	}

	logger.Info("Executing dependent activity during idle period",
		"activity_name", activity.ActivityName)

	// Execute the activity using the function reference
	var future workflow.Future
	if activity.ActivityFunc != nil {
		future = workflow.ExecuteActivity(ctx, activity.ActivityFunc, activity.Params)
	} else {
		return temporal.NewApplicationError("Activity function is nil", activity.ActivityName, nil)
	}

	// Store the current dependent future in the new variable
	workflowState.ActivityManager.CurrentDependentFuture = future

	// Activity has been started - now set up the completion handler
	selector.AddFuture(future, func(f workflow.Future) {
		logger := workflow.GetLogger(ctx)

		// Only process if future is actually ready (should always be true when called)
		if f.IsReady() {
			var result interface{}
			err := f.Get(ctx, &result)
			if err != nil {
				// This shouldn't happen as dependent activities are critical for workflow progress
				logger.Error("Dependent activity failed asynchronously",
					"error", err)
				// Return error instead of panic to allow workflow to handle gracefully
				return
			}

			// Success - dequeue the dependent activity and clear the future
			if activity, ok := workflowState.DequeueDependentActivity(); ok {
				workflowState.ActivityManager.CurrentDependentFuture = nil
				logger.Info("Dependent activity completed successfully asynchronously",
					"activity_name", activity.ActivityName)

				// Check if there are more dependent activities in the queue and execute them
				// This makes dependent activities truly sequential - one after another
				if !workflowState.IsDependentActivitiesQueueEmpty() && workflowState.ActivityManager.CurrentDependentFuture == nil {
					// The selector will unblock after this handler, and the main workflow loop
					// will iterate again, causing the next dependent activity to be executed.
					logger.Info("More dependent activities pending - will execute on next iteration")
				}
			}
		} else {
			logger.Warn("Future completion handler called but future is not ready")
		}
	})

	logger.Info("Dependent activity started and completion handler set up",
		"activity_name", activity.ActivityName)

	return nil
}

// executeAndMonitorIndependentActivities is a utility function for starting multiple independent activities
// in bulk, setting up their monitoring, and storing in the workflow state
func (as *ActivityService) ExecuteAndMonitorIndependentActivities(ctx workflow.Context, workflowState *model.BillWorkflowState, selector workflow.Selector) error {

	logger := workflow.GetLogger(ctx)

	activitiesToStart := workflowState.ActivityManager.IndependentActivities

	for _, activity := range activitiesToStart {
		logger.Info("Starting independent activity in bulk",
			"activity_name", activity.ActivityName)

		// Execute the activity using the function reference
		var future workflow.Future
		if activity.ActivityFunc != nil {
			future = workflow.ExecuteActivity(ctx, activity.ActivityFunc, activity.Params)
		} else {
			return temporal.NewApplicationError("Activity function is nil", activity.ActivityName, nil)
		}

		// Create future tracking for this activity and add to workflow state
		now := workflow.Now(ctx)
		workflowState.AddIndependentActivityFuture(future, activity.ActivityName, now)

		// Set up completion monitoring for this activity
		selector.AddFuture(future, func(f workflow.Future) {})
	}

	logger.Info("Bulk independent activities started successfully",
		"activity_count", len(activitiesToStart))

	return nil
}

// executeActivityCycle handles one complete cycle of activity execution and monitoring
// This includes dependent and independent activity execution with appropriate error handling
func (as *ActivityService) ExecuteActivityCycle(ctx workflow.Context, workflowState *model.BillWorkflowState, selector workflow.Selector) error {
	logger := workflow.GetLogger(ctx)

	// Execute and monitor dependent activities
	// This checks for activities to execute and sets up their future completion handlers
	err := as.ExecuteAndMonitorDependentActivities(ctx, workflowState, selector)
	if err != nil {
		logger.Error("Failed to execute dependent activities after signal processing", "error", err)
		// Return error instead of panic to allow workflow to handle gracefully
		return err
	}

	// Start any pending independent activities in bulk
	// Independent activities are truly independent and can run concurrently
	err = as.ExecuteAndMonitorIndependentActivities(ctx, workflowState, selector)
	if err != nil {
		logger.Error("Failed to start independent activities", "error", err)
		// For independent activities, we don't panic - just log and continue
	}

	return nil
}
