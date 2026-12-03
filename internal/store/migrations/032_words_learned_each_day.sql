-- How many words each owner learned each day: the word cards whose answer that day brought their streak up to the
-- goal that learns a card (one learned again, after a wrong answer, counts again). Learn › Today adds the days up by
-- week. When a card was learned wasn't kept before, so earlier days count none.
ALTER TABLE study_days ADD COLUMN learned INTEGER NOT NULL DEFAULT 0 CHECK (learned >= 0);
