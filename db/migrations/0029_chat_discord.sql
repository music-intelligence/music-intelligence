-- The chat bridged with Discord. A message posted on Discord has no MIB
-- account: user_id is empty and ext_author holds who wrote it there
-- ({"source": "discord", "id", "name", "avatar"}). discord_id is the same
-- message's id on Discord, either way round, so edits and deletes follow it.
ALTER TABLE chat_messages ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE chat_messages ADD COLUMN ext_author jsonb;
ALTER TABLE chat_messages ADD COLUMN discord_id text UNIQUE;
ALTER TABLE chat_messages ADD CONSTRAINT chat_messages_author CHECK (user_id IS NOT NULL OR ext_author IS NOT NULL);
