-- Databases opened via NewSqliteBackendWithDB can switch SQLite drivers.
-- Convert Go time.Time.String values written by modernc.org/sqlite to the
-- timestamp format understood by both modernc.org/sqlite and mattn/go-sqlite3.
-- For example, 2026-12-26 08:57:21.123456 -0600 CST m=+1.234567 becomes
-- 2026-12-26 08:57:21.123456-06:00. Only rewrite values with a Go zone suffix.
-- instr() finds the space after the time of day; the numeric offset follows it.
-- Rows that already use another form do not match and are left alone.

UPDATE {{ .Instances }} SET `completed_at` =
  substr(`completed_at`, 1, 10 + instr(substr(`completed_at`, 12), ' '))
  || substr(`completed_at`, 12 + instr(substr(`completed_at`, 12), ' '), 3)
  || ':'
  || substr(`completed_at`, 15 + instr(substr(`completed_at`, 12), ' '), 2)
WHERE `completed_at` GLOB '????-??-?? ??:??:??* [+-][0-9][0-9][0-9][0-9] *';

UPDATE {{ .Instances }} SET `locked_until` =
  substr(`locked_until`, 1, 10 + instr(substr(`locked_until`, 12), ' '))
  || substr(`locked_until`, 12 + instr(substr(`locked_until`, 12), ' '), 3)
  || ':'
  || substr(`locked_until`, 15 + instr(substr(`locked_until`, 12), ' '), 2)
WHERE `locked_until` GLOB '????-??-?? ??:??:??* [+-][0-9][0-9][0-9][0-9] *';

UPDATE {{ .Instances }} SET `sticky_until` =
  substr(`sticky_until`, 1, 10 + instr(substr(`sticky_until`, 12), ' '))
  || substr(`sticky_until`, 12 + instr(substr(`sticky_until`, 12), ' '), 3)
  || ':'
  || substr(`sticky_until`, 15 + instr(substr(`sticky_until`, 12), ' '), 2)
WHERE `sticky_until` GLOB '????-??-?? ??:??:??* [+-][0-9][0-9][0-9][0-9] *';

UPDATE {{ .PendingEvents }} SET `timestamp` =
  substr(`timestamp`, 1, 10 + instr(substr(`timestamp`, 12), ' '))
  || substr(`timestamp`, 12 + instr(substr(`timestamp`, 12), ' '), 3)
  || ':'
  || substr(`timestamp`, 15 + instr(substr(`timestamp`, 12), ' '), 2)
WHERE `timestamp` GLOB '????-??-?? ??:??:??* [+-][0-9][0-9][0-9][0-9] *';

UPDATE {{ .PendingEvents }} SET `visible_at` =
  substr(`visible_at`, 1, 10 + instr(substr(`visible_at`, 12), ' '))
  || substr(`visible_at`, 12 + instr(substr(`visible_at`, 12), ' '), 3)
  || ':'
  || substr(`visible_at`, 15 + instr(substr(`visible_at`, 12), ' '), 2)
WHERE `visible_at` GLOB '????-??-?? ??:??:??* [+-][0-9][0-9][0-9][0-9] *';

UPDATE {{ .History }} SET `timestamp` =
  substr(`timestamp`, 1, 10 + instr(substr(`timestamp`, 12), ' '))
  || substr(`timestamp`, 12 + instr(substr(`timestamp`, 12), ' '), 3)
  || ':'
  || substr(`timestamp`, 15 + instr(substr(`timestamp`, 12), ' '), 2)
WHERE `timestamp` GLOB '????-??-?? ??:??:??* [+-][0-9][0-9][0-9][0-9] *';

UPDATE {{ .History }} SET `visible_at` =
  substr(`visible_at`, 1, 10 + instr(substr(`visible_at`, 12), ' '))
  || substr(`visible_at`, 12 + instr(substr(`visible_at`, 12), ' '), 3)
  || ':'
  || substr(`visible_at`, 15 + instr(substr(`visible_at`, 12), ' '), 2)
WHERE `visible_at` GLOB '????-??-?? ??:??:??* [+-][0-9][0-9][0-9][0-9] *';

UPDATE {{ .Activities }} SET `timestamp` =
  substr(`timestamp`, 1, 10 + instr(substr(`timestamp`, 12), ' '))
  || substr(`timestamp`, 12 + instr(substr(`timestamp`, 12), ' '), 3)
  || ':'
  || substr(`timestamp`, 15 + instr(substr(`timestamp`, 12), ' '), 2)
WHERE `timestamp` GLOB '????-??-?? ??:??:??* [+-][0-9][0-9][0-9][0-9] *';

UPDATE {{ .Activities }} SET `visible_at` =
  substr(`visible_at`, 1, 10 + instr(substr(`visible_at`, 12), ' '))
  || substr(`visible_at`, 12 + instr(substr(`visible_at`, 12), ' '), 3)
  || ':'
  || substr(`visible_at`, 15 + instr(substr(`visible_at`, 12), ' '), 2)
WHERE `visible_at` GLOB '????-??-?? ??:??:??* [+-][0-9][0-9][0-9][0-9] *';

UPDATE {{ .Activities }} SET `locked_until` =
  substr(`locked_until`, 1, 10 + instr(substr(`locked_until`, 12), ' '))
  || substr(`locked_until`, 12 + instr(substr(`locked_until`, 12), ' '), 3)
  || ':'
  || substr(`locked_until`, 15 + instr(substr(`locked_until`, 12), ' '), 2)
WHERE `locked_until` GLOB '????-??-?? ??:??:??* [+-][0-9][0-9][0-9][0-9] *';
