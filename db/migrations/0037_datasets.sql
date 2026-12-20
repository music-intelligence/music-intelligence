-- Datasets join the catalog: the collections models are trained and tested on. An entry is a
-- document like the others (packages/schemas/dataset.json). Models name the datasets they
-- were trained on in their own document, under training.
CREATE TABLE datasets (
  id          text PRIMARY KEY,
  name        text NOT NULL,
  meta        jsonb NOT NULL DEFAULT '{}',
  doc         jsonb,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE catalog_revisions DROP CONSTRAINT catalog_revisions_kind_check;
ALTER TABLE catalog_revisions ADD CONSTRAINT catalog_revisions_kind_check
  CHECK (kind IN ('vendor', 'model', 'service', 'dataset', 'registry'));
