-- A profile and everything that belongs to it. The path is not here: it is
-- worked out from these facts every time it is asked for.
--
-- Levels and dates are stored as text (intermediate, 2026-12-07) so that the
-- file can be read with any SQLite tool. Study time is whole minutes.
--
-- The CHECK rules repeat what the service checks before it writes. They are
-- here so that a row no code path should produce is refused, not stored.

CREATE TABLE profiles (
    id       TEXT PRIMARY KEY,
    name     TEXT NOT NULL,
    headline TEXT NOT NULL,
    created  TEXT NOT NULL,
    updated  TEXT NOT NULL
) STRICT;

CREATE TABLE profile_skills (
    profile_id TEXT    NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    skill_id   INTEGER NOT NULL,
    level      TEXT    NOT NULL CHECK (level IN ('beginner', 'intermediate', 'advanced', 'expert')),
    years      REAL    NOT NULL CHECK (years >= 0),
    PRIMARY KEY (profile_id, skill_id)
) STRICT;

-- A profile has at most one goal. Everything recorded on the way to it hangs
-- off the goal and goes with it when the goal is replaced.
CREATE TABLE goals (
    profile_id   TEXT PRIMARY KEY REFERENCES profiles (id) ON DELETE CASCADE,
    kind         TEXT    NOT NULL,
    preset       TEXT    NOT NULL,
    title        TEXT    NOT NULL,
    description  TEXT    NOT NULL,
    set_at       TEXT    NOT NULL,
    pace_minutes INTEGER NOT NULL CHECK (pace_minutes > 0),
    pace_days    INTEGER NOT NULL CHECK (pace_days BETWEEN 1 AND 127), -- bit n is set when weekday n is a study day, Sunday being 0
    deadline     TEXT    NOT NULL, -- empty for none
    source       TEXT    NOT NULL, -- who read a project description: model, rules, or empty
    model        TEXT    NOT NULL,
    notice       TEXT    NOT NULL,
    dropped      TEXT    NOT NULL, -- JSON array of skill IDs
    pinned       TEXT    NOT NULL, -- JSON array of skill IDs, the first one first
    plan         TEXT    NOT NULL, -- JSON: the plan as it was last recorded
    planned      TEXT    NOT NULL  -- the day it was recorded, empty before the first
) STRICT;

CREATE TABLE goal_targets (
    profile_id TEXT    NOT NULL REFERENCES goals (profile_id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    skill_id   INTEGER NOT NULL,
    level      TEXT    NOT NULL CHECK (level IN ('beginner', 'intermediate', 'advanced', 'expert')),
    added      INTEGER NOT NULL CHECK (added IN (0, 1)), -- 1 when the person put it there
    reason     TEXT    NOT NULL,
    PRIMARY KEY (profile_id, skill_id)
) STRICT;

CREATE TABLE sessions (
    profile_id TEXT    NOT NULL REFERENCES goals (profile_id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    day        TEXT    NOT NULL,
    skill_id   INTEGER NOT NULL,
    minutes    INTEGER NOT NULL CHECK (minutes > 0),
    note       TEXT    NOT NULL,
    PRIMARY KEY (profile_id, position)
) STRICT;

CREATE TABLE completions (
    profile_id      TEXT    NOT NULL REFERENCES goals (profile_id) ON DELETE CASCADE,
    position        INTEGER NOT NULL,
    skill_id        INTEGER NOT NULL,
    from_level      TEXT    NOT NULL CHECK (from_level IN ('none', 'beginner', 'intermediate', 'advanced')),
    to_level        TEXT    NOT NULL CHECK (to_level IN ('beginner', 'intermediate', 'advanced', 'expert')),
    day             TEXT    NOT NULL,
    spent_minutes   INTEGER NOT NULL CHECK (spent_minutes >= 0),
    planned_minutes INTEGER NOT NULL CHECK (planned_minutes >= 0),
    PRIMARY KEY (profile_id, position)
) STRICT;

CREATE TABLE events (
    profile_id TEXT    NOT NULL REFERENCES goals (profile_id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    at         TEXT    NOT NULL,
    kind       TEXT    NOT NULL,
    summary    TEXT    NOT NULL,
    details    TEXT    NOT NULL, -- JSON array of sentences
    PRIMARY KEY (profile_id, position)
) STRICT;

CREATE TABLE briefings (
    profile_id TEXT    NOT NULL REFERENCES goals (profile_id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    skill_id   INTEGER NOT NULL,
    from_level TEXT    NOT NULL CHECK (from_level IN ('none', 'beginner', 'intermediate', 'advanced')),
    to_level   TEXT    NOT NULL CHECK (to_level IN ('beginner', 'intermediate', 'advanced', 'expert')),
    focus      TEXT    NOT NULL,
    practice   TEXT    NOT NULL, -- JSON array
    done_when  TEXT    NOT NULL, -- JSON array
    source     TEXT    NOT NULL,
    model      TEXT    NOT NULL,
    notice     TEXT    NOT NULL,
    at         TEXT    NOT NULL,
    PRIMARY KEY (profile_id, position)
) STRICT;
