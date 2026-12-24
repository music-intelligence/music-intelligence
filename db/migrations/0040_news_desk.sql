-- The news desk publishes by itself, asks for a person only in rare cases, and each story
-- that goes live is posted to social networks through Typefully an hour later.

-- review_note: why a draft needs an editor; alerted once (review_alerted_at).
-- live_at: when the story last became public, unlike published_at, the day of the event.
ALTER TABLE news
  ADD COLUMN review_note       text NOT NULL DEFAULT '' CHECK (char_length(review_note) <= 1000),
  ADD COLUMN review_alerted_at timestamptz,
  ADD COLUMN live_at           timestamptz;
UPDATE news SET live_at = published_at WHERE status = 'published';

CREATE FUNCTION news_set_live() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.status <> 'published' THEN
    NEW.live_at := NULL;
  ELSIF TG_OP = 'INSERT' OR OLD.status <> 'published' THEN
    NEW.live_at := greatest(now(), NEW.published_at);
  ELSIF NEW.published_at IS DISTINCT FROM OLD.published_at AND (OLD.live_at > now() OR NEW.published_at > now()) THEN
    NEW.live_at := greatest(now(), NEW.published_at); -- a scheduled story moved
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER news_live BEFORE INSERT OR UPDATE ON news FOR EACH ROW EXECUTE FUNCTION news_set_live();

-- One row per story sent to Typefully, so none is posted twice. The row outlives its story:
-- a deleted story's scheduled post still has to be cancelled.
--   creating   asked Typefully, no answer yet (stuck here: nobody knows, so never retried)
--   scheduled  in Typefully's queue
--   posted, cancelled, failed, skipped   done
CREATE TABLE news_social (
  id            bigserial PRIMARY KEY,
  news_id       bigint UNIQUE REFERENCES news(id) ON DELETE SET NULL,
  state         text NOT NULL CHECK (state IN ('creating', 'scheduled', 'posted', 'cancelled', 'failed', 'skipped')),
  social_set    bigint,
  draft_id      bigint,
  platforms     text[] NOT NULL DEFAULT '{}',
  body          text NOT NULL DEFAULT '', -- what was sent, to see when the story has changed
  scheduled_for timestamptz,
  note          text NOT NULL DEFAULT '',
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);
-- What was published before this existed is never posted.
INSERT INTO news_social (news_id, state) SELECT id, 'skipped' FROM news WHERE status = 'published';
