-- The post the news desk writes for social networks; empty: the story's opening is used.
ALTER TABLE news ADD COLUMN social text NOT NULL DEFAULT '' CHECK (char_length(social) <= 600);

-- A post written for the old wording must not outlive a correction: when the story's text or
-- headline changes and the post doesn't, the post goes back to the story's own words.
CREATE FUNCTION news_social_stale() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.social = OLD.social AND (NEW.dek <> OLD.dek OR NEW.title <> OLD.title) THEN
    NEW.social := '';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER news_social_stale BEFORE UPDATE ON news FOR EACH ROW EXECUTE FUNCTION news_social_stale();
