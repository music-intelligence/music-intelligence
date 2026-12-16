-- Link previews in the chat, as linkmetadata.com describes each page: kept
-- per URL so every message linking it shares one fetch. ok is false for a
-- page that could not be read or that was flagged unsafe (no preview shown).
CREATE TABLE chat_link_previews (
  url        text PRIMARY KEY,
  ok         boolean NOT NULL,
  data       jsonb,
  fetched_at timestamptz NOT NULL DEFAULT now()
);
