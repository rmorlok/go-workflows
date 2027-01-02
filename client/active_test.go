package client

import (
	"testing"

	"github.com/cschleiden/go-workflows/backend"
	"github.com/stretchr/testify/require"
)

// TestGetActiveWorkflowInstanceUnsupported checks compatibility with backends
// that only implement the original interface.
func TestGetActiveWorkflowInstanceUnsupported(t *testing.T) {
	c := New(&backend.MockBackend{})
	active, err := c.GetActiveWorkflowInstance(t.Context(), "test")
	require.ErrorAs(t, err, &backend.ErrNotSupported{})
	require.Nil(t, active)
}
