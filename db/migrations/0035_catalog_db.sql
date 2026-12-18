-- The catalog moves from YAML in git to the database: vendors, models and services, and
-- the capability and licence registries, are edited in Admin › Catalog or with
-- `mib catalog`, without a commit or a deploy. What benchmark runs must reproduce
-- (families, tasks, protocols, experiments, systems, briefs) stays in git.
--
-- Each row keeps its whole document in `doc`, in the shape its schema in
-- packages/schemas describes (the shape the YAML had). The other columns and `meta` are
-- derived from it on every save, so the readers stay as they were.

ALTER TABLE vendors ADD COLUMN doc jsonb;
ALTER TABLE vendors ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE vendors ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE models ADD COLUMN doc jsonb;
ALTER TABLE models ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE models ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE services ADD COLUMN doc jsonb;
ALTER TABLE services ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE services ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();

-- Whole-document registries: 'capabilities' (groups, features, specs) and 'licences'
-- (uses and licences). capability_groups and capabilities stay their derived tables.
CREATE TABLE catalog_registries (
  id          text PRIMARY KEY CHECK (id IN ('capabilities', 'licences')),
  doc         jsonb NOT NULL,
  updated_at  timestamptz NOT NULL DEFAULT now()
);

-- Every change to the catalog, public: who, when, from what source, and the document
-- before and after. Entries imported from git carry the commit dates and author 'git'.
CREATE TABLE catalog_revisions (
  id          bigserial PRIMARY KEY,
  kind        text NOT NULL CHECK (kind IN ('vendor', 'model', 'service', 'registry')),
  item_id     text NOT NULL,
  action      text NOT NULL CHECK (action IN ('create', 'update', 'delete', 'import')),
  user_id     uuid REFERENCES users(id) ON DELETE SET NULL,
  source      text NOT NULL DEFAULT '' CHECK (length(source) <= 2000),
  note        text NOT NULL DEFAULT '' CHECK (length(note) <= 1000),
  before      jsonb,
  after       jsonb,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX catalog_revisions_item ON catalog_revisions (kind, item_id, created_at DESC);
CREATE INDEX catalog_revisions_recent ON catalog_revisions (created_at DESC);

-- What an API key may do: 'judge' (an AI judge's votes, as before) or 'catalog' (save
-- catalog entries and News drafts, for `mib catalog` and the news desk). A key is one or
-- the other, never an editor's session.
ALTER TABLE api_keys ADD COLUMN scope text NOT NULL DEFAULT 'judge' CHECK (scope IN ('judge', 'catalog'));
