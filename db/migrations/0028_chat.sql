-- Community chat. Channels are rows, so more can be added without a change to
-- the code; it starts with one, 'public'. Who may post is per channel:
-- everyone (guests too), people (registered accounts) or admins (announcements).
--
-- Messages keep the author's own words (markdown source); the web app parses
-- them into a tree and never renders them as HTML. Removing a message hides it
-- (deleted_at), so a reply can still say that what it answered was removed.
--
-- chat_reads: how far each account has read in each channel, for the unread
-- count beside Chat in the sidebar.
CREATE TABLE chat_channels (
  slug         text PRIMARY KEY CHECK (slug ~ '^[a-z0-9][a-z0-9-]{0,30}$'),
  title        text NOT NULL,
  topic        text NOT NULL DEFAULT '',
  sort         int NOT NULL DEFAULT 0,
  post         text NOT NULL DEFAULT 'everyone' CHECK (post IN ('everyone', 'people', 'admins')),
  archived_at  timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);
INSERT INTO chat_channels (slug, title, topic) VALUES
  ('public', 'public', 'Music AI, the benchmark, and what you heard today.');

CREATE TABLE chat_messages (
  id          bigserial PRIMARY KEY,
  channel     text NOT NULL REFERENCES chat_channels(slug) ON UPDATE CASCADE,
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  body        text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 2000),
  reply_to    bigint REFERENCES chat_messages(id) ON DELETE SET NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  edited_at   timestamptz,
  deleted_at  timestamptz,
  deleted_by  uuid REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX chat_messages_channel ON chat_messages (channel, id DESC);
CREATE INDEX chat_messages_user ON chat_messages (user_id);

CREATE TABLE chat_reads (
  user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  channel    text NOT NULL REFERENCES chat_channels(slug) ON DELETE CASCADE ON UPDATE CASCADE,
  last_read  bigint NOT NULL,
  PRIMARY KEY (user_id, channel)
);
