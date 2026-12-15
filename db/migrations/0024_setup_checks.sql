-- Setup check (optional for now): a short listening check of a judge's playback
-- setup on one device, and which check each vote was made with. Private: only
-- the judge sees their results; never in open-data releases or on profiles
-- (a profile shows only the "Setup checked" achievement).
CREATE TABLE setup_checks (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at  timestamptz NOT NULL DEFAULT now(),
  -- What the judge says they listen on.
  device      text NOT NULL CHECK (device IN ('wired', 'wireless', 'builtin', 'speakers', 'other')),
  -- Scored by the API from the trials: left and right told apart every time;
  -- the headphone test (Huggins pitch) passed; 64 kbps MP3 told from lossless;
  -- a 50 Hz tone heard (null: that step was skipped).
  stereo      boolean NOT NULL,
  headphones  boolean NOT NULL,
  compression boolean NOT NULL,
  bass        boolean,
  -- Every trial: what played and what the judge answered.
  trials      jsonb NOT NULL,
  user_agent  text
);
CREATE INDEX setup_checks_user ON setup_checks (user_id, created_at DESC);

-- The check the judge's browser had when they voted (null: none, or older than 30 days).
ALTER TABLE battles ADD COLUMN setup_check uuid REFERENCES setup_checks(id) ON DELETE SET NULL;
