-- Papers join the catalog: research on music and audio AI. An entry is a document like the
-- others (packages/schemas/paper.json). It names the models, datasets and makers it is about;
-- their pages find it from there.
CREATE TABLE papers (
  id          text PRIMARY KEY,
  name        text NOT NULL,
  meta        jsonb NOT NULL DEFAULT '{}',
  doc         jsonb,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE catalog_revisions DROP CONSTRAINT catalog_revisions_kind_check;
ALTER TABLE catalog_revisions ADD CONSTRAINT catalog_revisions_kind_check
  CHECK (kind IN ('vendor', 'model', 'service', 'dataset', 'paper', 'registry'));
