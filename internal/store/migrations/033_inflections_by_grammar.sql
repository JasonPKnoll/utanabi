-- The grammar guide finds the lines of your songs that use a grammar point, and a conjugation is a step of a word's
-- inflections: this finds a step's words by its grammar point without reading every step there is.
CREATE INDEX word_inflections_by_grammar ON word_inflections (grammar_point_id, word_id);
