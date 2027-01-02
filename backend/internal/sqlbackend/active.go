// Package sqlbackend shares queries between SQL backends with compatible schemas.
package sqlbackend

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/cschleiden/go-workflows/backend"
	"github.com/cschleiden/go-workflows/backend/history"
	"github.com/cschleiden/go-workflows/backend/internal/sqlnames"
	"github.com/cschleiden/go-workflows/core"
)

// GetActiveWorkflowInstance reads a single active execution and its start.
// The two key names are schema constants supplied by the backend. All runtime
// values, including the requested instance ID, are passed as query parameters.
func GetActiveWorkflowInstance(ctx context.Context, db *sql.DB, tables sqlnames.Names, instanceKey, eventKey, instanceID string) (*backend.ActiveWorkflowInstance, error) {
	// The first checkpoint moves the start event from pending to history.
	// Read both in the same statement so the move cannot race the lookup.
	// Count the joined rows to reject duplicate starts or active executions,
	// keeping the instance row even if its event or attributes are missing.
	query := fmt.Sprintf(`
		WITH active AS (
			SELECT execution_id, queue, parent_instance_id, parent_execution_id, parent_schedule_event_id
			FROM %[1]s WHERE %[2]s = $1 AND state = $2
		), starts AS (
			SELECT execution_id, %[3]s AS event_id FROM %[4]s JOIN active USING (execution_id)
			WHERE instance_id = $1 AND event_type = $3
			UNION ALL
			SELECT execution_id, %[3]s AS event_id FROM %[5]s JOIN active USING (execution_id)
			WHERE instance_id = $1 AND event_type = $3
		)
		SELECT i.execution_id, i.queue, i.parent_instance_id, i.parent_execution_id,
		       i.parent_schedule_event_id, a.data, COUNT(*) OVER ()
		FROM active i
		LEFT JOIN starts s ON s.execution_id = i.execution_id
		LEFT JOIN %[6]s a ON a.instance_id = $1 AND a.execution_id = i.execution_id AND a.%[3]s = s.event_id`,
		tables.Instances, instanceKey, eventKey, tables.PendingEvents, tables.History, tables.Attributes)

	var executionID string
	var queue sql.NullString
	var parentID, parentExecutionID *string
	var parentEventID *int64
	var data []byte
	var count int
	err := db.QueryRowContext(ctx, query, instanceID, core.WorkflowInstanceStateActive,
		history.EventType_WorkflowExecutionStarted).Scan(
		&executionID, &queue, &parentID, &parentExecutionID, &parentEventID, &data, &count)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, backend.ErrInstanceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("reading active workflow instance: %w", err)
	}
	if count != 1 || len(data) == 0 || !queue.Valid {
		return nil, backend.ErrInvalidWorkflowStart
	}

	attrs, err := history.DeserializeAttributes(history.EventType_WorkflowExecutionStarted, data)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", backend.ErrInvalidWorkflowStart, err)
	}
	start, ok := attrs.(*history.ExecutionStartedAttributes)
	if !ok || start == nil || start.Name == "" {
		return nil, backend.ErrInvalidWorkflowStart
	}

	instance := core.NewWorkflowInstance(instanceID, executionID)
	if parentID != nil || parentExecutionID != nil || parentEventID != nil {
		if parentID == nil || parentExecutionID == nil || parentEventID == nil {
			return nil, backend.ErrInvalidWorkflowStart
		}
		instance.Parent = core.NewWorkflowInstance(*parentID, *parentExecutionID)
		instance.ParentEventID = *parentEventID
	}
	return &backend.ActiveWorkflowInstance{
		Instance: instance,
		Queue:    core.Queue(queue.String),
		Name:     start.Name,
		Inputs:   start.Inputs,
	}, nil
}
