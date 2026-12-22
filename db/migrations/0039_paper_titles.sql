-- Papers are listed by their own titles: the line written for lists (headline) is gone from
-- packages/schemas/paper.json, so it leaves the entries too. Past revisions keep it.
UPDATE papers SET doc = doc - 'headline', meta = meta - 'headline'
WHERE doc ? 'headline' OR meta ? 'headline';
