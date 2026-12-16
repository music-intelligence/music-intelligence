-- Ideas: what people would like MIB to build next, and their upvotes (/ideas).
-- Anyone with an account (a guest one is enough) can post and vote; the MIB
-- team sets each idea's status and can add a short note.
CREATE TABLE ideas (
  id          bigserial PRIMARY KEY,
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title       text NOT NULL CHECK (char_length(title) BETWEEN 4 AND 100),
  body        text NOT NULL DEFAULT '' CHECK (char_length(body) <= 2000),
  area        text NOT NULL CHECK (area IN ('battles', 'benchmarks', 'catalog', 'site', 'data', 'community')),
  status      text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'planned', 'building', 'done', 'declined')),
  note        text NOT NULL DEFAULT '' CHECK (char_length(note) <= 600),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX ideas_title ON ideas (lower(title));

CREATE TABLE idea_votes (
  idea_id     bigint NOT NULL REFERENCES ideas(id) ON DELETE CASCADE,
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (idea_id, user_id)
);
CREATE INDEX idea_votes_user ON idea_votes (user_id);
