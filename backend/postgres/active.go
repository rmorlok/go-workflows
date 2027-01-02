package postgres

import (
	"context"

	"github.com/cschleiden/go-workflows/backend"
	"github.com/cschleiden/go-workflows/backend/internal/sqlbackend"
)

var _ backend.ActiveWorkflowInstanceReader = (*postgresBackend)(nil)

// GetActiveWorkflowInstance reads the active execution and its original start.
func (pb *postgresBackend) GetActiveWorkflowInstance(ctx context.Context, instanceID string) (*backend.ActiveWorkflowInstance, error) {
	return sqlbackend.GetActiveWorkflowInstance(ctx, pb.db, pb.tables, "instance_id", "event_id", instanceID)
}
