-- Setup check in parts: a judge runs the parts (left and right, headphones,
-- compression, bass) in any order, one at a time. Each finished part saves a new
-- check row carrying every part run so far on that device; a part not run is null.
-- Compression has two levels: a 32 kbps MP3 copy (easy), then 64 kbps (hard).
ALTER TABLE setup_checks
  ALTER COLUMN stereo DROP NOT NULL,
  ALTER COLUMN headphones DROP NOT NULL,
  ALTER COLUMN compression DROP NOT NULL,
  -- The highest bitrate whose copy the judge told from the original (32 or 64);
  -- null: told neither apart, or not run. From now on `compression` means the
  -- 32 kbps level was passed; checks before this migration tested only 64 kbps.
  ADD COLUMN compression_kbps smallint CHECK (compression_kbps IN (32, 64)),
  -- A check counts for votes until its oldest part is 30 days old.
  ADD COLUMN valid_until timestamptz;

UPDATE setup_checks SET compression_kbps = 64 WHERE compression;
UPDATE setup_checks SET valid_until = created_at + interval '30 days';
ALTER TABLE setup_checks ALTER COLUMN valid_until SET NOT NULL;
