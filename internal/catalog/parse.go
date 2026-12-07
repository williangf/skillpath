package catalog

import (
	"cmp"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The shape of the hackathon's skills.json.
type kitSkill struct {
	ID     SkillID `json:"id"`
	Name   string  `json:"name"`
	Parent SkillID `json:"parent_id"` // null for a skill without a category
}

// The shape of the curated overlay. It refers to skills by name so that a
// person can read and edit it.
type (
	overlay struct {
		Skills    []overlaySkill    `json:"skills"`
		Families  []overlayFamily   `json:"families"`
		Transfers []overlayTransfer `json:"transfers"`
		Presets   []overlayPreset   `json:"presets"`
	}

	// An entry without an ID adds data to a skill from the hackathon file.
	// An entry with an ID defines a skill that file does not have.
	overlaySkill struct {
		ID       SkillID              `json:"id"`
		Name     string               `json:"name"`
		Parent   string               `json:"parent"`
		Hours    int                  `json:"hours"`
		Aliases  []string             `json:"aliases"`
		Keywords []string             `json:"keywords"`
		Requires []overlayRequirement `json:"requires"`
	}

	overlayRequirement struct {
		Skill string `json:"skill"`
		Level Level  `json:"level"`
	}

	// A family is a group of skills that each shorten the way into the
	// others by the same share.
	overlayFamily struct {
		Name    string   `json:"name"`
		Share   float64  `json:"share"`
		Note    string   `json:"note"`
		Members []string `json:"members"`
	}

	// A transfer between two named skills. It wins over a family default.
	overlayTransfer struct {
		From  string  `json:"from"`
		To    string  `json:"to"`
		Share float64 `json:"share"`
		Note  string  `json:"note"`
	}

	overlayPreset struct {
		ID       string               `json:"id"`
		Kind     PresetKind           `json:"kind"`
		Title    string               `json:"title"`
		Summary  string               `json:"summary"`
		Requires []overlayRequirement `json:"requires"`
	}
)

var slug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// maxHours is the longest a single skill may take to reach intermediate.
// Anything above it is a typing mistake, or several skills under one name.
const maxHours = 1000

// Parse builds a catalog from the hackathon's skill file and a curated
// overlay. The overlay is edited by hand, so Parse reports every problem it
// finds instead of stopping at the first one.
func Parse(kit, curriculum []byte) (*Catalog, error) {
	var kitSkills []kitSkill
	if err := json.Unmarshal(kit, &kitSkills, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("catalog: reading the skill file: %w", err)
	}
	var curated overlay
	if err := json.Unmarshal(curriculum, &curated, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("catalog: reading the curated overlay: %w", err)
	}

	b := builder{
		skills:   make(map[SkillID]*Skill),
		names:    make(map[string]SkillID),
		labels:   make(map[string]SkillID),
		pairs:    make(map[pair]Transfer),
		explicit: make(map[pair]bool),
	}
	b.addKit(kitSkills)
	b.addCurated(curated.Skills)
	b.addTransfers(curated.Transfers)
	b.addFamilies(curated.Families)
	b.addPresets(curated.Presets)
	b.checkParents()
	b.checkCycles()

	if err := errors.Join(b.errs...); err != nil {
		return nil, fmt.Errorf("catalog: invalid data:\n%w", err)
	}
	return b.catalog(), nil
}

// pair is the key of a transfer: from, to.
type pair [2]SkillID

// builder collects the catalog and everything wrong with its input.
type builder struct {
	skills   map[SkillID]*Skill
	names    map[string]SkillID // folded canonical names
	labels   map[string]SkillID // folded names and aliases
	pairs    map[pair]Transfer
	explicit map[pair]bool // pairs set by name, which families must not override
	presets  []Preset
	errs     []error
}

func (b *builder) failf(format string, args ...any) {
	b.errs = append(b.errs, fmt.Errorf(format, args...))
}

// add registers a skill under its name.
func (b *builder) add(s Skill) {
	b.skills[s.ID] = &s
	b.names[fold(s.Name)] = s.ID
	b.labels[fold(s.Name)] = s.ID
}

func (b *builder) addKit(kit []kitSkill) {
	for _, k := range kit {
		switch owner, taken := b.names[fold(k.Name)]; {
		case k.ID <= 0 || k.ID >= FirstCuratedID:
			b.failf("skill file: %q has ID %d, outside 1 to %d", k.Name, k.ID, FirstCuratedID-1)
		case strings.TrimSpace(k.Name) == "":
			b.failf("skill file: skill %d has no name", k.ID)
		case b.skills[k.ID] != nil:
			b.failf("skill file: ID %d is used by %q and %q", k.ID, b.skills[k.ID].Name, k.Name)
		case taken:
			b.failf("skill file: the name %q is used by skills %d and %d", k.Name, owner, k.ID)
		default:
			b.add(Skill{ID: k.ID, Name: k.Name, Parent: k.Parent})
		}
	}
	for _, k := range kit {
		if k.Parent != 0 && b.skills[k.Parent] == nil {
			b.failf("skill file: %q has parent %d, which is not in the file", k.Name, k.Parent)
		}
	}
}

func (b *builder) addCurated(entries []overlaySkill) {
	// First the skills the overlay defines, so that later entries can
	// refer to them whatever the order of the file.
	targets := make([]*Skill, len(entries))
	seen := make(map[SkillID]bool)
	for i, e := range entries {
		id, known := b.names[fold(e.Name)]
		switch {
		case strings.TrimSpace(e.Name) == "":
			b.failf("overlay: skill entry %d has no name", i+1)
			continue
		case e.ID == 0 && !known:
			b.failf("overlay: %q is not in the skill file; give it an id from %d up to add it", e.Name, FirstCuratedID)
			continue
		case e.ID != 0 && e.ID < FirstCuratedID:
			b.failf("overlay: %q has id %d; curated skills start at %d", e.Name, e.ID, FirstCuratedID)
			continue
		case e.ID != 0 && known:
			b.failf("overlay: %q defines a skill that already exists", e.Name)
			continue
		case e.ID != 0 && b.skills[e.ID] != nil:
			b.failf("overlay: id %d is used by %q and %q", e.ID, b.skills[e.ID].Name, e.Name)
			continue
		case e.ID != 0:
			id = e.ID
			b.add(Skill{ID: id, Name: e.Name, Curated: true})
		}
		if seen[id] {
			b.failf("overlay: %q has more than one entry", e.Name)
			continue
		}
		seen[id] = true
		targets[i] = b.skills[id]
	}

	for i, e := range entries {
		s := targets[i]
		if s == nil {
			continue
		}
		if e.Hours <= 0 || e.Hours > maxHours {
			b.failf("overlay: %q needs hours above zero and up to %d", e.Name, maxHours)
		}
		s.Effort = time.Duration(e.Hours) * time.Hour

		switch {
		case e.Parent == "":
		case !s.Curated:
			b.failf("overlay: %q comes from the skill file, which already decides its parent", e.Name)
		default:
			s.Parent, _ = b.resolve("overlay: parent of "+e.Name, e.Parent)
		}

		for _, alias := range e.Aliases {
			if fold(alias) == "" {
				b.failf("overlay: %q has an empty alias", e.Name)
				continue
			}
			if owner, taken := b.labels[fold(alias)]; taken {
				b.failf("overlay: alias %q of %q already means %q", alias, e.Name, b.skills[owner].Name)
				continue
			}
			b.labels[fold(alias)] = s.ID
			s.Aliases = append(s.Aliases, alias)
		}

		for _, keyword := range e.Keywords {
			if keyword == "" || keyword != fold(keyword) {
				b.failf("overlay: keyword %q of %q must be lower case, without extra spaces", keyword, e.Name)
				continue
			}
			s.Keywords = append(s.Keywords, keyword)
		}

		s.Requires = b.requirements("overlay: "+e.Name, e.Requires)
		if slices.ContainsFunc(s.Requires, func(r Requirement) bool { return r.Skill == s.ID }) {
			b.failf("overlay: %q requires itself", e.Name)
		}
	}

	for _, id := range slices.Sorted(maps.Keys(b.skills)) {
		if s := b.skills[id]; !seen[id] {
			b.failf("overlay: %q has no entry, so nothing says how long it takes to learn", s.Name)
		}
	}
}

// resolve finds a skill by its canonical name.
func (b *builder) resolve(where, name string) (SkillID, bool) {
	id, ok := b.names[fold(name)]
	if !ok {
		b.failf("%s: there is no skill called %q", where, name)
	}
	return id, ok
}

// requirements turns named requirements into checked ones.
func (b *builder) requirements(where string, named []overlayRequirement) []Requirement {
	var out []Requirement
	for _, n := range named {
		id, ok := b.resolve(where, n.Skill)
		switch {
		case !ok:
		case n.Level < Beginner || !n.Level.Valid():
			b.failf("%s: %q must be required at a level from beginner to expert", where, n.Skill)
		case slices.ContainsFunc(out, func(r Requirement) bool { return r.Skill == id }):
			b.failf("%s: %q is listed twice", where, n.Skill)
		default:
			out = append(out, Requirement{Skill: id, Level: n.Level})
		}
	}
	return out
}

func (b *builder) addTransfers(named []overlayTransfer) {
	for _, n := range named {
		where := fmt.Sprintf("overlay: transfer from %q to %q", n.From, n.To)
		from, okFrom := b.resolve(where, n.From)
		to, okTo := b.resolve(where, n.To)
		key := pair{from, to}
		switch {
		case !okFrom || !okTo:
		case from == to:
			b.failf("%s: a skill cannot shorten itself", where)
		case n.Share <= 0 || n.Share > 1:
			b.failf("%s: share %v is outside 0 to 1", where, n.Share)
		case strings.TrimSpace(n.Note) == "":
			b.failf("%s: needs a note saying what carries over", where)
		case b.explicit[key]:
			b.failf("%s: listed twice", where)
		case b.requires(to, from):
			b.failf("%s: %q is a prerequisite of %q, whose hours already assume it", where, n.From, n.To)
		default:
			b.explicit[key] = true
			b.pairs[key] = Transfer{From: from, To: to, Share: n.Share, Note: n.Note}
		}
	}
}

func (b *builder) addFamilies(families []overlayFamily) {
	for _, f := range families {
		where := fmt.Sprintf("overlay: family %q", f.Name)
		var members []SkillID
		for _, name := range f.Members {
			id, ok := b.resolve(where, name)
			switch {
			case !ok:
			case slices.Contains(members, id):
				b.failf("%s: %q is listed twice", where, name)
			default:
				members = append(members, id)
			}
		}
		switch {
		case strings.TrimSpace(f.Name) == "":
			b.failf("overlay: a family has no name")
			continue
		case f.Share <= 0 || f.Share > 1:
			b.failf("%s: share %v is outside 0 to 1", where, f.Share)
			continue
		case strings.TrimSpace(f.Note) == "":
			b.failf("%s: needs a note saying what carries over", where)
			continue
		case len(members) < 2:
			b.failf("%s: needs at least two members", where)
			continue
		}
		for _, from := range members {
			for _, to := range members {
				key := pair{from, to}
				// A pair set by name keeps its own share and note, and the
				// hours of a skill already assume its prerequisites.
				if from == to || b.explicit[key] || b.requires(to, from) || b.pairs[key].Share >= f.Share {
					continue
				}
				b.pairs[key] = Transfer{From: from, To: to, Share: f.Share, Note: f.Note}
			}
		}
	}
}

// requires reports whether prerequisite has to be known before skill, be it
// directly or through other skills. It runs before the check for cycles, so
// it remembers where it has been.
func (b *builder) requires(skill, prerequisite SkillID) bool {
	seen := make(map[SkillID]bool)
	var walk func(id SkillID) bool
	walk = func(id SkillID) bool {
		s := b.skills[id]
		if s == nil || seen[id] {
			return false
		}
		seen[id] = true
		return slices.ContainsFunc(s.Requires, func(r Requirement) bool {
			return r.Skill == prerequisite || walk(r.Skill)
		})
	}
	return walk(skill)
}

func (b *builder) addPresets(named []overlayPreset) {
	for _, n := range named {
		where := fmt.Sprintf("overlay: preset %q", n.ID)
		p := Preset{ID: n.ID, Kind: n.Kind, Title: n.Title, Summary: n.Summary}
		p.Requires = b.requirements(where, n.Requires)
		switch {
		case !slug.MatchString(n.ID):
			b.failf("%s: the id must be lower-case words joined by hyphens", where)
		case slices.ContainsFunc(b.presets, func(q Preset) bool { return q.ID == n.ID }):
			b.failf("%s: listed twice", where)
		case n.Kind != Role && n.Kind != Stack:
			b.failf("%s: kind %q is neither %q nor %q", where, n.Kind, Role, Stack)
		case strings.TrimSpace(n.Title) == "" || strings.TrimSpace(n.Summary) == "":
			b.failf("%s: needs a title and a summary", where)
		case len(n.Requires) == 0:
			b.failf("%s: requires no skills", where)
		default:
			b.presets = append(b.presets, p)
		}
	}
	slices.SortStableFunc(b.presets, func(x, y Preset) int {
		return cmp.Compare(kindRank(x.Kind), kindRank(y.Kind))
	})
}

func kindRank(k PresetKind) int {
	if k == Role {
		return 0
	}
	return 1
}

// checkParents makes sure the categories form a tree: following Parent from
// any skill has to end at a skill without one.
func (b *builder) checkParents() {
	for _, id := range slices.Sorted(maps.Keys(b.skills)) {
		seen := map[SkillID]bool{id: true}
		for at := b.skills[id].Parent; at != 0; at = b.skills[at].Parent {
			if b.skills[at] == nil {
				break // reported where the parent was read
			}
			if seen[at] {
				b.failf("categories form a loop through %q", b.skills[at].Name)
				return // one loop is enough to report
			}
			seen[at] = true
		}
	}
}

// checkCycles makes sure no skill requires itself through other skills,
// because such a group could never be ordered into a path.
func (b *builder) checkCycles() {
	const (
		unvisited = iota
		visiting
		done
	)
	state := make(map[SkillID]int, len(b.skills))
	var trail []string

	var visit func(id SkillID) bool
	visit = func(id SkillID) bool {
		s := b.skills[id]
		switch state[id] {
		case done:
			return true
		case visiting:
			from := slices.Index(trail, s.Name)
			b.failf("overlay: prerequisites form a cycle: %s", strings.Join(slices.Concat(trail[from:], []string{s.Name}), " requires "))
			return false
		}
		state[id] = visiting
		trail = append(trail, s.Name)
		for _, r := range s.Requires {
			if !visit(r.Skill) {
				return false
			}
		}
		trail = trail[:len(trail)-1]
		state[id] = done
		return true
	}

	for _, id := range slices.Sorted(maps.Keys(b.skills)) {
		if !visit(id) {
			return // one cycle is enough to report
		}
	}
}

// catalog freezes what was collected.
//
// Every slice a caller can reach is clipped to its length. A catalog is
// shared, and appending to a slice with room to spare would write into
// memory the next caller sees too.
func (b *builder) catalog() *Catalog {
	c := &Catalog{
		skills:    make([]Skill, 0, len(b.skills)),
		byID:      make(map[SkillID]int, len(b.skills)),
		byName:    b.labels,
		transfers: make(map[SkillID][]Transfer),
		presets:   slices.Clip(b.presets),
	}
	for i := range c.presets {
		c.presets[i].Requires = slices.Clip(c.presets[i].Requires)
	}
	for _, s := range b.skills {
		s.Requires = slices.Clip(s.Requires)
		s.Aliases = slices.Clip(s.Aliases)
		s.Keywords = slices.Clip(s.Keywords)
		c.skills = append(c.skills, *s)
	}
	slices.SortFunc(c.skills, func(x, y Skill) int {
		return cmp.Or(cmp.Compare(fold(x.Name), fold(y.Name)), cmp.Compare(x.ID, y.ID))
	})
	for i, s := range c.skills {
		c.byID[s.ID] = i
	}

	for _, t := range b.pairs {
		c.transfers[t.To] = append(c.transfers[t.To], t)
	}
	for to, list := range c.transfers {
		// The name settles ties, so that the order never depends on the
		// order a map happened to be walked in.
		slices.SortFunc(list, func(x, y Transfer) int {
			return cmp.Or(cmp.Compare(y.Share, x.Share), cmp.Compare(c.Name(x.From), c.Name(y.From)))
		})
		c.transfers[to] = slices.Clip(list)
	}
	return c
}
