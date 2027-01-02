-- SQLite requires dropping every index that references a column before the column.
DROP INDEX IF EXISTS {{ .IdxInstancesLockedUntilCompletedAtQueue }};
ALTER TABLE {{ .Instances }} DROP COLUMN `queue`;
CREATE INDEX {{ .IdxInstancesLockedUntilCompletedAt }} ON {{ .Instances }} (`locked_until`, `sticky_until`, `completed_at`, `worker`);

DROP INDEX IF EXISTS {{ .IdxActivitiesInstanceIDExecutionIDWorkerQueue }};
DROP INDEX IF EXISTS {{ .IdxActivitiesLockedUntilQueue }};
ALTER TABLE {{ .Activities }} DROP COLUMN `queue`;
CREATE INDEX {{ .IdxActivitiesInstanceIDExecutionIDWorker }} ON {{ .Activities }} (`instance_id`, `execution_id`, `worker`);
CREATE INDEX {{ .IdxActivitiesLockedUntil }} ON {{ .Activities }} (`locked_until`);
