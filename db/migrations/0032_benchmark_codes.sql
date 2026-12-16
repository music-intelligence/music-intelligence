-- Benchmark codes by area (v0.144): Create, Manipulate, Understand, Interact.
-- F1–F4 → C1–C4, F5–F7 → M1–M3, F8 → U1, F9–F10 → I1–I2, and the ids built
-- on them: tasks (f1-lyrics-to-song → c1-lyrics-to-song) and experiments
-- (2026-12-f5-vocals → 2026-12-m1-vocals). Votes, takes, leaderboards and
-- scores move with them; audio is stored by content hash, so no file moves.
-- The understanding item set keeps its frozen name (f8-pairs@v1, its seed and
-- generator version), which the generated questions were built from.
-- Runs in one transaction (see api/internal/migrate).

CREATE FUNCTION pg_temp.mib_family(c text) RETURNS text LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE c
    WHEN 'F1' THEN 'C1' WHEN 'F2' THEN 'C2' WHEN 'F3' THEN 'C3' WHEN 'F4' THEN 'C4'
    WHEN 'F5' THEN 'M1' WHEN 'F6' THEN 'M2' WHEN 'F7' THEN 'M3'
    WHEN 'F8' THEN 'U1'
    WHEN 'F9' THEN 'I1' WHEN 'F10' THEN 'I2'
    ELSE c END
$$;

-- Ids and codes inside any text: whole tokens only (F16 and F32 stay, and so do hashes).
CREATE FUNCTION pg_temp.mib_recode(s text) RETURNS text LANGUAGE sql IMMUTABLE AS $$
  SELECT
    regexp_replace(regexp_replace(regexp_replace(regexp_replace(regexp_replace(
    regexp_replace(regexp_replace(regexp_replace(regexp_replace(regexp_replace(
    regexp_replace(regexp_replace(regexp_replace(regexp_replace(regexp_replace(
    regexp_replace(regexp_replace(s,
      '\mf1-lyrics-to-song\M', 'c1-lyrics-to-song', 'g'),
      '\mf1-native-instrumental\M', 'c1-native-instrumental', 'g'),
      '\mf1-text-to-song\M', 'c1-text-to-song', 'g'),
      '\mf1-score-to-music\M', 'c1-score-to-music', 'g'),
      '\mf4-text-to-sound\M', 'c4-text-to-sound', 'g'),
      '\mf5-vocals\M', 'm1-vocals', 'g'),
      '\mf8-perception', 'u1-perception', 'g'),
      '\mF10\M', 'I2', 'g'),
      '\mF1\M', 'C1', 'g'),
      '\mF2\M', 'C2', 'g'),
      '\mF3\M', 'C3', 'g'),
      '\mF4\M', 'C4', 'g'),
      '\mF5\M', 'M1', 'g'),
      '\mF6\M', 'M2', 'g'),
      '\mF7\M', 'M3', 'g'),
      '\mF8\M', 'U1', 'g'),
      '\mF9\M', 'I1', 'g')
$$;

-- Keys first, with the links between them lifted for the move.
ALTER TABLE tasks DROP CONSTRAINT tasks_family_code_fkey;
ALTER TABLE leaderboards DROP CONSTRAINT leaderboards_family_code_fkey;
ALTER TABLE experiments DROP CONSTRAINT experiments_task_id_fkey;
ALTER TABLE outputs DROP CONSTRAINT outputs_experiment_id_fkey;
ALTER TABLE battles DROP CONSTRAINT battles_experiment_id_fkey;
ALTER TABLE leaderboards DROP CONSTRAINT leaderboards_experiment_id_fkey;
ALTER TABLE output_failures DROP CONSTRAINT output_failures_experiment_id_fkey;
ALTER TABLE reference_scores DROP CONSTRAINT reference_scores_experiment_id_fkey;

UPDATE families SET code = pg_temp.mib_family(code) WHERE code ~ '^F[0-9]+$';
UPDATE tasks SET family_code = pg_temp.mib_family(family_code), id = pg_temp.mib_recode(id), config = pg_temp.mib_recode(config::text)::jsonb;
UPDATE leaderboards SET family_code = pg_temp.mib_family(family_code) WHERE family_code IS NOT NULL;
UPDATE experiments SET id = pg_temp.mib_recode(id), task_id = pg_temp.mib_recode(task_id), config = pg_temp.mib_recode(config::text)::jsonb;
UPDATE outputs SET experiment_id = pg_temp.mib_recode(experiment_id), meta = pg_temp.mib_recode(meta::text)::jsonb
  WHERE experiment_id ~ '-f[0-9]+-' OR meta::text ~ '\mf[0-9]+-';
UPDATE battles SET experiment_id = pg_temp.mib_recode(experiment_id) WHERE experiment_id ~ '-f[0-9]+-';
UPDATE battles SET deal = pg_temp.mib_recode(deal::text)::jsonb WHERE deal IS NOT NULL AND deal::text ~ '\mf[0-9]+-|\mF[0-9]+\M';
UPDATE leaderboards SET experiment_id = pg_temp.mib_recode(experiment_id) WHERE experiment_id IS NOT NULL;
UPDATE leaderboards SET experiments = (SELECT coalesce(array_agg(pg_temp.mib_recode(e) ORDER BY i), '{}') FROM unnest(experiments) WITH ORDINALITY AS x(e, i));
UPDATE leaderboards SET rows = pg_temp.mib_recode(rows::text)::jsonb WHERE rows::text ~ '\mf[0-9]+-|\mF[0-9]+\M';
UPDATE output_failures SET experiment_id = pg_temp.mib_recode(experiment_id);
UPDATE reference_scores SET experiment_id = pg_temp.mib_recode(experiment_id), results = pg_temp.mib_recode(results::text)::jsonb;

ALTER TABLE tasks ADD CONSTRAINT tasks_family_code_fkey FOREIGN KEY (family_code) REFERENCES families(code);
ALTER TABLE leaderboards ADD CONSTRAINT leaderboards_family_code_fkey FOREIGN KEY (family_code) REFERENCES families(code);
ALTER TABLE experiments ADD CONSTRAINT experiments_task_id_fkey FOREIGN KEY (task_id) REFERENCES tasks(id);
ALTER TABLE outputs ADD CONSTRAINT outputs_experiment_id_fkey FOREIGN KEY (experiment_id) REFERENCES experiments(id);
ALTER TABLE battles ADD CONSTRAINT battles_experiment_id_fkey FOREIGN KEY (experiment_id) REFERENCES experiments(id);
ALTER TABLE leaderboards ADD CONSTRAINT leaderboards_experiment_id_fkey FOREIGN KEY (experiment_id) REFERENCES experiments(id);
ALTER TABLE output_failures ADD CONSTRAINT output_failures_experiment_id_fkey FOREIGN KEY (experiment_id) REFERENCES experiments(id);
ALTER TABLE reference_scores ADD CONSTRAINT reference_scores_experiment_id_fkey FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE;

-- Everything else that names them: imported catalog data (the next import
-- rewrites it anyway), queued jobs and capability lists.
UPDATE systems SET meta = pg_temp.mib_recode(meta::text)::jsonb WHERE meta::text ~ '\mf[0-9]+-|\mF[0-9]+\M';
UPDATE briefs SET meta = pg_temp.mib_recode(meta::text)::jsonb WHERE meta::text ~ '\mf[0-9]+-|\mF[0-9]+\M';
UPDATE models SET meta = pg_temp.mib_recode(meta::text)::jsonb WHERE meta::text ~ '\mf[0-9]+-|\mF[0-9]+\M';
UPDATE jobs SET payload = pg_temp.mib_recode(payload::text)::jsonb WHERE payload::text ~ '\mf[0-9]+-|\mF[0-9]+\M';
UPDATE brief_pools SET description = pg_temp.mib_recode(description) WHERE description ~ '\mf[0-9]+-|\mF[0-9]+\M';
UPDATE capabilities SET families = (SELECT coalesce(array_agg(pg_temp.mib_family(f) ORDER BY i), '{}') FROM unnest(families) WITH ORDINALITY AS x(f, i));
