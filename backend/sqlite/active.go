package sqlite

import (
	"context"

	"github.com/cschleiden/go-workflows/backend"
	"github.com/cschleiden/go-workflows/backend/internal/sqlbackend"
)

var _ backend.ActiveWorkflowInstanceReader = (*sqliteBackend)(nil)

// GetActiveWorkflowInstance reads the active execution and its original start.
func (sb *sqliteBackend) GetActiveWorkflowInstance(ctx context.Context, instanceID string) (*backend.ActiveWorkflowInstance, error) {
	return sqlbackend.GetActiveWorkflowInstance(ctx, sb.db, sb.tables, "id", "id", instanceID)
}
