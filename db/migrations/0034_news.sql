-- News (/news): the Music Intelligence team's newspaper on music AI. Two kinds:
-- articles (longer pieces with a Markdown body) and briefs (short news, usually
-- pointing to where it was reported). Only published pieces are public.
CREATE TABLE news (
  id            bigserial PRIMARY KEY,
  kind          text NOT NULL CHECK (kind IN ('article', 'brief')),
  slug          text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 90),
  title         text NOT NULL CHECK (char_length(title) BETWEEN 4 AND 160),
  -- An article's standfirst; a brief's whole text. Markdown links allowed, so the limit on
  -- what reads (600 or 1,000 characters) is the API's; this one is on the stored text.
  dek           text NOT NULL DEFAULT '' CHECK (char_length(dek) <= 2000),
  -- Markdown: an article's body, or a brief's optional more.
  body          text NOT NULL DEFAULT '' CHECK (char_length(body) <= 80000),
  section       text NOT NULL CHECK (section IN ('models', 'research', 'apps', 'industry', 'rights', 'culture')),
  source_name   text NOT NULL DEFAULT '' CHECK (char_length(source_name) <= 80),
  source_url    text NOT NULL DEFAULT '' CHECK (source_url = '' OR source_url ~ '^https?://'),
  image_url     text NOT NULL DEFAULT '' CHECK (image_url = '' OR image_url ~ '^(https?://|/)'),
  image_caption text NOT NULL DEFAULT '' CHECK (char_length(image_caption) <= 300),
  -- What the story covers in the catalogue: pages of this site (/models/google/lyria-4,
  -- /vendors/lalal, /providers/monody), shown as cards on the story's page.
  related       text[] NOT NULL DEFAULT '{}' CHECK (cardinality(related) <= 8),
  -- The lead story on the front page while it is the newest featured article.
  featured      boolean NOT NULL DEFAULT false,
  status        text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
  author_id     uuid REFERENCES users(id) ON DELETE SET NULL,
  published_at  timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CHECK (status = 'draft' OR published_at IS NOT NULL)
);
CREATE INDEX news_published ON news (published_at DESC) WHERE status = 'published';

-- Links: judges post what they found (a URL, its title, a line on why it matters) and vote,
-- as on Hacker News. The best become stories: an editor writes one, or has a model draft it
-- for review (ai_note keeps the model's view of whether it's news). When the story is
-- published, the link is covered and its poster is credited and earns XP.
CREATE TABLE news_links (
  id          bigserial PRIMARY KEY,
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  url         text NOT NULL CHECK (url ~ '^https?://' AND char_length(url) <= 2000),
  -- url_key: the address without what varies (www., a trailing slash, tracking parameters),
  -- so the same story posted twice is one link with two votes.
  url_key     text NOT NULL UNIQUE,
  title       text NOT NULL CHECK (char_length(title) BETWEEN 4 AND 200),
  site        text NOT NULL DEFAULT '' CHECK (char_length(site) <= 80),
  note        text NOT NULL DEFAULT '' CHECK (char_length(note) <= 600),
  status      text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'drafted', 'covered', 'passed')),
  news_id     bigint REFERENCES news(id) ON DELETE SET NULL,
  ai_note     text NOT NULL DEFAULT '' CHECK (char_length(ai_note) <= 1000),
  created_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz
);
CREATE INDEX news_links_created ON news_links (created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX news_links_user ON news_links (user_id, created_at DESC);
CREATE INDEX news_links_news ON news_links (news_id) WHERE news_id IS NOT NULL;

CREATE TABLE news_link_votes (
  link_id     bigint NOT NULL REFERENCES news_links(id) ON DELETE CASCADE,
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (link_id, user_id)
);
CREATE INDEX news_link_votes_user ON news_link_votes (user_id);

-- Discussion under each story and each link: registered judges' comments, in Markdown
-- (rendered like the chat's, never as HTML). Removing one hides it (deleted_at).
CREATE TABLE news_comments (
  id          bigserial PRIMARY KEY,
  news_id     bigint REFERENCES news(id) ON DELETE CASCADE,
  link_id     bigint REFERENCES news_links(id) ON DELETE CASCADE,
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  body        text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 2000),
  created_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz,
  deleted_by  uuid REFERENCES users(id) ON DELETE SET NULL,
  CHECK ((news_id IS NULL) <> (link_id IS NULL))
);
CREATE INDEX news_comments_news ON news_comments (news_id, id) WHERE news_id IS NOT NULL;
CREATE INDEX news_comments_link ON news_comments (link_id, id) WHERE link_id IS NOT NULL;
CREATE INDEX news_comments_user ON news_comments (user_id, created_at DESC);
