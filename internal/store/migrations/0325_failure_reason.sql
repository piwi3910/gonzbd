-- The precise reason a job failed (GONZBD-206): a stable code such as
-- unpack.password_missing and its parameters as JSON, next to the coarse
-- failure_code. A cancelled job records user.cancelled.
ALTER TABLE jobs ADD COLUMN reason_code TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN reason_params TEXT NOT NULL DEFAULT '';

-- Failed jobs from before keep the default reason of their coarse code.
UPDATE jobs SET reason_code = CASE failure_code
    WHEN 'fetch_failed' THEN 'intake.fetch_failed'
    WHEN 'articles_missing' THEN 'download.articles_missing'
    WHEN 'verify_failed' THEN 'verify.failed'
    WHEN 'repair_insufficient' THEN 'repair.failed'
    WHEN 'password_required' THEN 'unpack.password_missing'
    WHEN 'encrypted_no_password' THEN 'unpack.encrypted'
    WHEN 'unwanted_extension' THEN 'unpack.unwanted_extension'
    WHEN 'extract_failed' THEN 'unpack.failed'
    WHEN 'no_space' THEN 'download.disk_full'
    WHEN 'publish_failed' THEN 'publish.failed'
    WHEN 'interrupted' THEN 'system.interrupted'
    WHEN 'past_retention' THEN 'download.past_retention'
    ELSE 'system.unknown'
  END
WHERE state = 'failed' AND reason_code = '';
UPDATE jobs SET reason_code = 'user.cancelled' WHERE state = 'cancelled' AND reason_code = '';
