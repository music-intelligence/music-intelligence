-- Guests try battles for fun: they skip the community rules, and a battle
-- dealt to a guest is a trial. Trial votes never count (leaderboards, open
-- data, vote totals), not even after the guest registers, unless the judge
-- then ticks "Count my votes from trying it out", having agreed to the rules.
-- Battles of accounts that are guests now become trials; former guests who
-- already registered keep their votes counted, as they were told.
ALTER TABLE battles ADD COLUMN trial boolean NOT NULL DEFAULT false;
UPDATE battles b SET trial = true FROM users u WHERE u.id = b.user_id AND u.kind = 'guest';
