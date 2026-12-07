package learning

import (
	"context"
	"fmt"
	"uuid"

	"github.com/williangf/skillpath/internal/catalog"
)

// The example profile: an invented developer with years of front-end work
// and a little of the back end. Nobody real is described here.
var example = struct {
	name, headline string
	skills         []exampleSkill
}{
	name:     "Alex Rivers",
	headline: "Front-end developer, eight years of JavaScript",
	skills: []exampleSkill{
		{"JavaScript", catalog.Advanced, 8},
		{"TypeScript", catalog.Advanced, 5},
		{"React.js", catalog.Advanced, 5},
		{"HTML", catalog.Advanced, 8},
		{"CSS", catalog.Advanced, 8},
		{"Node.js", catalog.Intermediate, 3},
		{"Express.js", catalog.Intermediate, 3},
		{"Jest", catalog.Intermediate, 4},
		{"REST API", catalog.Intermediate, 5},
		{"API", catalog.Intermediate, 5},
		{"JSON", catalog.Advanced, 8},
		{"Git", catalog.Intermediate, 8},
		{"SQL", catalog.Beginner, 2},
		{"Docker", catalog.Beginner, 1},
		{"Linux", catalog.Beginner, 3},
	},
}

type exampleSkill struct {
	name  string
	level catalog.Level
	years float64
}

// CreateExample stores the example profile, so that the service can be
// tried without typing a profile in first.
func (s *Service) CreateExample(ctx context.Context) (Profile, error) {
	now := s.now()
	p := Profile{ID: uuid.NewV7(), Name: example.name, Headline: example.headline, Created: now, Updated: now}
	for _, e := range example.skills {
		skill, ok := s.catalog.Lookup(e.name)
		if !ok {
			return Profile{}, fmt.Errorf("learning: the example profile names %q, which is not in the catalog", e.name)
		}
		p.know(Known{Skill: skill.ID, Level: e.level, Years: e.years})
	}
	if err := s.store.Create(ctx, p); err != nil {
		return Profile{}, err
	}
	return p, nil
}
