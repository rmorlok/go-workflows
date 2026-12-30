package client

import (
	"context"

	"github.com/cschleiden/go-workflows/backend"
)

// GetActiveWorkflowInstance reads the active execution and its original inputs
// in one snapshot, even before the first worker has picked up the workflow.
// It returns backend.ErrInstanceNotFound if none is active, backend.ErrInvalidWorkflowStart
// for an unreadable or ambiguous start, or backend.ErrNotSupported for backends
// without this capability. The execution may finish as soon as it is read.
func (c *Client) GetActiveWorkflowInstance(ctx context.Context, instanceID string) (*backend.ActiveWorkflowInstance, error) {
	reader, ok := c.backend.(backend.ActiveWorkflowInstanceReader)
	if !ok {
		return nil, backend.ErrNotSupported{Message: "active workflow instance lookup"}
	}
	return reader.GetActiveWorkflowInstance(ctx, instanceID)
}
