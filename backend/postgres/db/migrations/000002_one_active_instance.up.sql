-- Only WorkflowInstanceStateActive (0) owns the ID. Finished and continued
-- executions keep their history without blocking a new execution.
CREATE UNIQUE INDEX {{ .IdxInstancesOneActive }} ON {{ .Instances }} (instance_id) WHERE state = 0;
