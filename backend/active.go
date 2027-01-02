package backend

import (
	"context"
	"errors"

	"github.com/cschleiden/go-workflows/backend/payload"
	"github.com/cschleiden/go-workflows/workflow"
)

// ErrInvalidWorkflowStart indicates that the active execution has no unique,
// readable workflow start. Callers must not guess which execution to use.
var ErrInvalidWorkflowStart = errors.New("missing, ambiguous or invalid workflow start")

// ActiveWorkflowInstance describes the execution currently running for an
// instance ID. Inputs are the original arguments encoded by the backend's converter.
type ActiveWorkflowInstance struct {
	Instance *workflow.Instance
	Queue    workflow.Queue // Effective queue, including an inherited parent queue.
	Name     string
	Inputs   []payload.Payload
}

// ActiveWorkflowInstanceReader is an optional backend capability for recovering
// an active execution without knowing its execution ID.
type ActiveWorkflowInstanceReader interface {
	// GetActiveWorkflowInstance returns ErrInstanceNotFound if no execution is
	// active, or ErrInvalidWorkflowStart if its start cannot be identified.
	GetActiveWorkflowInstance(ctx context.Context, instanceID string) (*ActiveWorkflowInstance, error)
}
