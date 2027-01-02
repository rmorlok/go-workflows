package sqlite

import (
	"testing"

	"github.com/cschleiden/go-workflows/backend"
	"github.com/cschleiden/go-workflows/client"
	"github.com/stretchr/testify/require"
)

// TestInvalidWorkflowStart ensures incomplete or ambiguous starts never look
// like a valid execution or an unused instance ID.
func TestInvalidWorkflowStart(t *testing.T) {
	for name, damage := range map[string]string{
		"missing event":      "DELETE FROM pending_events",
		"missing attributes": "DELETE FROM attributes",
		"corrupt attributes": "UPDATE attributes SET data = 'invalid'",
		"duplicate start":    "INSERT INTO history SELECT * FROM pending_events",
	} {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			b := NewInMemoryBackend()
			defer b.Close()
			c := client.New(b)
			instance, err := c.CreateWorkflowInstance(ctx, client.WorkflowInstanceOptions{InstanceID: "test"}, "workflow")
			require.NoError(t, err)

			// Simulate corruption in a private database after a successful start.
			_, err = b.db.ExecContext(ctx, damage)
			require.NoError(t, err)
			active, err := c.GetActiveWorkflowInstance(ctx, instance.InstanceID)
			require.ErrorIs(t, err, backend.ErrInvalidWorkflowStart)
			require.Nil(t, active)
		})
	}
}
