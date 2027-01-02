package test

import (
	"sync"
	"testing"
	"time"

	"github.com/cschleiden/go-workflows/backend"
	"github.com/cschleiden/go-workflows/backend/history"
	"github.com/cschleiden/go-workflows/client"
	"github.com/cschleiden/go-workflows/core"
	"github.com/cschleiden/go-workflows/workflow"
	"github.com/stretchr/testify/require"
)

// ActiveWorkflowInstance exercises lookup across the first checkpoint, child
// creation and execution completion on a fresh backend.
func ActiveWorkflowInstance(t *testing.T, b backend.Backend) {
	t.Helper()
	ctx := t.Context()
	c := client.New(b)
	opts := client.WorkflowInstanceOptions{InstanceID: "parent", Queue: "active-tests"}

	// A pending start must be readable immediately, without a worker.
	_, err := c.GetActiveWorkflowInstance(ctx, opts.InstanceID)
	require.ErrorIs(t, err, backend.ErrInstanceNotFound)
	parent, err := c.CreateWorkflowInstance(ctx, opts, "parentWorkflow", "original")
	require.NoError(t, err)
	pending, err := c.GetActiveWorkflowInstance(ctx, opts.InstanceID)
	require.NoError(t, err)
	require.Equal(t, parent, pending.Instance)
	require.Equal(t, opts.Queue, pending.Queue)
	require.Equal(t, "parentWorkflow", pending.Name)
	require.Len(t, pending.Inputs, 1)
	var input string
	require.NoError(t, b.Options().Converter.From(pending.Inputs[0], &input))
	require.Equal(t, "original", input)

	// Move the parent start into history and enqueue a child on its inherited queue.
	task, err := b.GetWorkflowTask(ctx, []workflow.Queue{opts.Queue})
	require.NoError(t, err)
	require.NotNil(t, task)
	child := core.NewSubWorkflowInstance("child", "first", parent, 7)
	start := &history.WorkflowEvent{
		WorkflowInstance: child,
		HistoryEvent: history.NewPendingEvent(time.Now(), history.EventType_WorkflowExecutionStarted,
			&history.ExecutionStartedAttributes{Name: "childWorkflow"}),
	}
	err = b.CompleteWorkflowTask(ctx, task, core.WorkflowInstanceStateActive, task.NewEvents, nil, nil, []*history.WorkflowEvent{start})
	require.NoError(t, err)
	checkpointed, err := c.GetActiveWorkflowInstance(ctx, opts.InstanceID)
	require.NoError(t, err)
	require.Equal(t, pending, checkpointed)
	active, err := c.GetActiveWorkflowInstance(ctx, child.InstanceID)
	require.NoError(t, err)
	require.Equal(t, child, active.Instance)
	require.Equal(t, opts.Queue, active.Queue)
	require.Equal(t, "childWorkflow", active.Name)

	// Completed executions must not mask a later start with the same instance ID.
	task, err = b.GetWorkflowTask(ctx, []workflow.Queue{opts.Queue})
	require.NoError(t, err)
	require.NotNil(t, task)
	require.NoError(t, b.CompleteWorkflowTask(ctx, task, core.WorkflowInstanceStateFinished, task.NewEvents, nil, nil, nil))
	_, err = c.GetActiveWorkflowInstance(ctx, child.InstanceID)
	require.ErrorIs(t, err, backend.ErrInstanceNotFound)
	replacement, err := c.CreateWorkflowInstance(ctx, client.WorkflowInstanceOptions{InstanceID: child.InstanceID}, "otherWorkflow")
	require.NoError(t, err)
	active, err = c.GetActiveWorkflowInstance(ctx, child.InstanceID)
	require.NoError(t, err)
	require.Equal(t, replacement, active.Instance)
	require.Equal(t, "otherWorkflow", active.Name)
}

// ConcurrentWorkflowStarts races two independent connections against the
// same instance ID and checks that the winner owns the only pending start.
func ConcurrentWorkflowStarts(t *testing.T, first, second backend.Backend) {
	t.Helper()
	ctx := t.Context()
	opts := client.WorkflowInstanceOptions{InstanceID: "racing", Queue: "racing"}
	clients := []*client.Client{client.New(first), client.New(second)}

	// Start both clients without sharing an in-process lock or database pool.
	ready := make(chan struct{})
	var wg sync.WaitGroup
	var instances [2]*workflow.Instance
	var errs [2]error
	for i, c := range clients {
		wg.Go(func() {
			<-ready
			instances[i], errs[i] = c.CreateWorkflowInstance(ctx, opts, "workflow", i)
		})
	}
	close(ready)
	wg.Wait()

	// A duplicate must return the normal sentinel, not a driver error.
	winner := 0
	if errs[0] != nil {
		winner = 1
	}
	require.NoError(t, errs[winner])
	require.ErrorIs(t, errs[1-winner], backend.ErrInstanceAlreadyExists)
	active, err := clients[1-winner].GetActiveWorkflowInstance(ctx, opts.InstanceID)
	require.NoError(t, err)
	require.Equal(t, instances[winner], active.Instance)
	require.Len(t, active.Inputs, 1)
	var input int
	require.NoError(t, first.Options().Converter.From(active.Inputs[0], &input))
	require.Equal(t, winner, input)

	// Completing the winner frees the ID. The losing start queued no work.
	task, err := first.GetWorkflowTask(ctx, []workflow.Queue{opts.Queue})
	require.NoError(t, err)
	require.NotNil(t, task)
	require.Equal(t, instances[winner], task.WorkflowInstance)
	require.Len(t, task.NewEvents, 1)
	require.NoError(t, first.CompleteWorkflowTask(ctx, task, core.WorkflowInstanceStateFinished, task.NewEvents, nil, nil, nil))
	task, err = second.GetWorkflowTask(ctx, []workflow.Queue{opts.Queue})
	require.NoError(t, err)
	require.Nil(t, task)
}
