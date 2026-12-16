-- A name to show beside the @username (which stays the handle: unique, used
-- in links and @mentions), and whether to stay off the who's-online lists.
ALTER TABLE users ADD COLUMN display_name text NOT NULL DEFAULT '' CHECK (char_length(display_name) <= 32);
ALTER TABLE users ADD COLUMN invisible boolean NOT NULL DEFAULT false;
