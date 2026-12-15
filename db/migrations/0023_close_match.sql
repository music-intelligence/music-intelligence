-- Close match: a label shown before the vote when the two systems are rated
-- almost the same, run as an experiment on half of the eligible battles.
--
-- expected_a: the chance that A's system beats B's, from the experiment's latest
-- people's board when the battle was dealt (Bradley-Terry on the Elo scale:
-- 1 / (1 + 10^(-(rating_a - rating_b) / 400))). Null when either system has too
-- few battles for its rating to say much, for AI judges, and for older battles.
-- close_label: set only for close pairs (expected_a between 0.4 and 0.6): true
-- when the listener saw "Close match", false when it was held back on purpose
-- (the comparison group). Null for every other battle.
ALTER TABLE battles ADD COLUMN expected_a double precision CHECK (expected_a BETWEEN 0 AND 1);
ALTER TABLE battles ADD COLUMN close_label boolean;
