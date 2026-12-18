-- Providers is called Services (v0.171): /providers/<id> became /services/<id>.
-- The old addresses redirect; stories store the new ones, so their cards are found.
UPDATE news SET related = ARRAY(
    SELECT regexp_replace(p, '^/providers/', '/services/') FROM unnest(related) WITH ORDINALITY AS t(p, n) ORDER BY n)
  WHERE EXISTS (SELECT 1 FROM unnest(related) AS p WHERE p LIKE '/providers/%');
UPDATE news SET
    dek = regexp_replace(dek, '\]\(((https://musicintelligence\.xyz)?)/providers(?=[/)?#])', '](\1/services', 'g'),
    body = regexp_replace(body, '\]\(((https://musicintelligence\.xyz)?)/providers(?=[/)?#])', '](\1/services', 'g')
  WHERE dek LIKE '%/providers%' OR body LIKE '%/providers%';
