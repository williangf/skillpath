-- Advice on a step speaks of what the adviser was told about it: "you know
-- TypeScript, which covers part of the way", "Docker builds on this". What
-- it was told is kept beside the advice, in one line of text, so that the
-- advice is shown only while the step would still be described the same
-- way. Advice from before this column has an empty line, which no step
-- matches: it is asked for again.

ALTER TABLE briefings ADD COLUMN basis TEXT NOT NULL DEFAULT '';
