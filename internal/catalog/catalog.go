package catalog

import (
	_ "embed" // for the two data files below
	"fmt"
	"iter"
	"slices"
	"strings"
	"time"
)

// The hackathon's skill graph, byte for byte as it was handed out.
//
//go:embed data/skills.json
var kitJSON []byte

// What the hackathon file does not say, curated by hand.
//
//go:embed data/curriculum.json
var curriculumJSON []byte

// SkillID identifies a skill. IDs below [FirstCuratedID] come from the
// hackathon's skills.json; skills that only exist in the curated overlay are
// numbered from there, so the two can never collide.
type SkillID int

// FirstCuratedID is the lowest ID a curated skill may have.
const FirstCuratedID SkillID = 10000

// Skill is one node of the graph.
//
// Parent is the category the hackathon file puts the skill in. It is a
// taxonomy, not a learning order: Kotlin sits under Android there, and
// nobody has to learn Android before Kotlin. What has to come first is in
// Requires.
type Skill struct {
	ID      SkillID
	Name    string
	Parent  SkillID // zero when the skill has no category
	Curated bool    // true when the skill is not in the hackathon file

	// Effort is the focused study time from knowing nothing to
	// [Intermediate], for someone who already meets Requires.
	Effort time.Duration

	// Requires lists what should be known before starting, and how well.
	Requires []Requirement

	// Aliases are other names people use for the skill, matched exactly.
	Aliases []string

	// Keywords are lower-case phrases that point at the skill when they
	// turn up in free text.
	Keywords []string
}

// Requirement asks for a skill at a level or better.
type Requirement struct {
	Skill SkillID
	Level Level
}

// Transfer says that knowing From shortens the way into To: Share of the
// effort up to [Intermediate] is already covered. Note tells the learner
// what carries over and what does not.
type Transfer struct {
	From, To SkillID
	Share    float64 // in (0, 1]
	Note     string
}

// PresetKind says what sort of goal a preset describes.
type PresetKind string

// The kinds of preset.
const (
	Role  PresetKind = "role"  // a job to grow into
	Stack PresetKind = "stack" // a language and its tools to pick up
)

// Preset is a ready-made goal: a named set of skills and the level each
// one is needed at, most important first.
type Preset struct {
	ID       string // a stable slug, safe in URLs
	Kind     PresetKind
	Title    string
	Summary  string
	Requires []Requirement
}

// Catalog is the skill graph the service plans against. It is built once
// and never changes, so it is safe to share between goroutines. Slices
// reached through it must not be modified.
type Catalog struct {
	skills    []Skill // sorted by name
	byID      map[SkillID]int
	byName    map[string]SkillID // folded names and aliases
	transfers map[SkillID][]Transfer
	presets   []Preset
}

// Load builds the catalog from the data embedded in the binary.
func Load() (*Catalog, error) {
	return Parse(kitJSON, curriculumJSON)
}

// Len reports how many skills the catalog holds.
func (c *Catalog) Len() int { return len(c.skills) }

// Skill returns the skill with the given ID.
func (c *Catalog) Skill(id SkillID) (Skill, bool) {
	i, ok := c.byID[id]
	if !ok {
		return Skill{}, false
	}
	return c.skills[i], true
}

// Name returns the name of a skill, or "skill 42" when the catalog has no
// skill with that ID. It is meant for messages, not for logic.
func (c *Catalog) Name(id SkillID) string {
	if s, ok := c.Skill(id); ok {
		return s.Name
	}
	return fmt.Sprintf("skill %d", id)
}

// Lookup finds a skill by name or alias, ignoring case and extra spaces.
func (c *Catalog) Lookup(name string) (Skill, bool) {
	id, ok := c.byName[fold(name)]
	if !ok {
		return Skill{}, false
	}
	return c.Skill(id)
}

// Skills iterates over every skill in name order.
func (c *Catalog) Skills() iter.Seq[Skill] {
	return slices.Values(c.skills)
}

// Transfers returns what shortens the way into a skill, strongest first.
func (c *Catalog) Transfers(to SkillID) []Transfer {
	return c.transfers[to]
}

// Presets iterates over the ready-made goals: roles first, then stacks, each
// group in the order the curated file lists them.
func (c *Catalog) Presets() iter.Seq[Preset] {
	return slices.Values(c.presets)
}

// Preset returns the ready-made goal with the given ID.
func (c *Catalog) Preset(id string) (Preset, bool) {
	i := slices.IndexFunc(c.presets, func(p Preset) bool { return p.ID == id })
	if i < 0 {
		return Preset{}, false
	}
	return c.presets[i], true
}

// fold reduces a name to the form names are compared in.
func fold(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}
