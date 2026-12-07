package catalog

import (
	"fmt"
	"strings"
)

// Level says how well someone knows a skill.
//
// The zero value, None, means the skill is not known at all, so a missing
// map entry or an unset field reads correctly without a special case.
// Levels are ordered: comparing two of them with < or > is meaningful.
type Level int

// The levels, from no knowledge to deep expertise.
const (
	None Level = iota
	Beginner
	Intermediate
	Advanced
	Expert
)

var levelNames = [...]string{
	None:         "none",
	Beginner:     "beginner",
	Intermediate: "intermediate",
	Advanced:     "advanced",
	Expert:       "expert",
}

// Levels returns the levels a person can hold or aim for, lowest first.
// None is left out: it is the absence of a level, not one of them.
func Levels() []Level {
	return []Level{Beginner, Intermediate, Advanced, Expert}
}

// ParseLevel returns the level named s. Case and surrounding space are
// ignored, so values typed into a form or a JSON body parse the same way.
func ParseLevel(s string) (Level, error) {
	name := strings.ToLower(strings.TrimSpace(s))
	for level, known := range levelNames {
		if known == name {
			return Level(level), nil
		}
	}
	return None, fmt.Errorf("catalog: unknown level %q", s)
}

// Valid reports whether l is one of the declared levels, None included.
func (l Level) Valid() bool {
	return l >= None && l <= Expert
}

// String returns the lower-case name of the level, the same text
// [Level.MarshalText] writes.
func (l Level) String() string {
	if !l.Valid() {
		return fmt.Sprintf("Level(%d)", int(l))
	}
	return levelNames[l]
}

// MarshalText implements [encoding.TextMarshaler], so a level travels as
// its name in JSON and in the database rather than as a bare number.
func (l Level) MarshalText() ([]byte, error) {
	if !l.Valid() {
		return nil, fmt.Errorf("catalog: invalid level %d", int(l))
	}
	return []byte(levelNames[l]), nil
}

// UnmarshalText implements [encoding.TextUnmarshaler].
func (l *Level) UnmarshalText(text []byte) error {
	parsed, err := ParseLevel(string(text))
	if err != nil {
		return err
	}
	*l = parsed
	return nil
}

var milestones = [...]string{
	None:         "You have not started yet.",
	Beginner:     "You can follow a guide, read simple code and explain the core ideas in your own words.",
	Intermediate: "You can build and debug a small feature on your own, and you know where to look when you are stuck.",
	Advanced:     "You can design with it, review other people's work and explain the trade-offs you made.",
	Expert:       "You can set the direction for a team and solve problems nobody has written up yet.",
}

// Milestone describes what someone at this level can do, in words a
// learner can check themselves against before calling a step done.
func (l Level) Milestone() string {
	if !l.Valid() {
		return ""
	}
	return milestones[l]
}
