-- Services: where people can use music AI models (a maker's own service, a
-- hosting platform, an aggregator, an app or a local runtime), and which
-- catalog models each offers. YAML in benchmark/services is the source of truth.
CREATE TABLE services (
  id    text PRIMARY KEY,
  name  text NOT NULL,
  meta  jsonb NOT NULL DEFAULT '{}'
);

CREATE TABLE service_offers (
  service_id text NOT NULL REFERENCES services (id) ON DELETE CASCADE,
  model_id   text NOT NULL REFERENCES models (id) ON DELETE CASCADE,
  sort       int  NOT NULL DEFAULT 0,
  meta       jsonb NOT NULL DEFAULT '{}',
  PRIMARY KEY (service_id, model_id)
);
CREATE INDEX service_offers_model ON service_offers (model_id);
