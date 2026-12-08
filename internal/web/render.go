package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/phrase"
	"github.com/williangf/skillpath/internal/planner"
)

//go:embed templates
var templateFiles embed.FS

// appName is what the service calls itself on its pages.
const appName = "Skillpath"

// pageNames are the pages of the service. Each is the layout, the shared
// partials and one file of its own.
var pageNames = []string{"home", "profile", "goal", "path", "error"}

// page is what every page shows around its own content. A handler sets the
// title and, for a page that belongs to a profile, the profile it belongs
// to; render fills in the rest.
type page struct {
	Title string
	Nav   *nav

	App   string
	Notes []note    // what the last action did
	Model modelView // who answers the advisor's questions
	Demo  *demoView // nil unless the service was started to be shown off

	// Here is the address of this page, for a form that comes back to it.
	// A handler sets it when the page is not at the address that was asked
	// for, as when a form is shown again.
	Here string
}

// nav says which profile a page belongs to, and which of its pages it is.
type nav struct {
	Base   string // the address of the profile
	Name   string
	Active tab
}

// tab is one of the pages a profile has.
type tab string

// The pages of a profile, by the names the layout knows them by.
const (
	tabProfile tab = "profile"
	tabGoal    tab = "goal"
	tabPath    tab = "path"
)

// framed is a page's data: the frame every page has, and whatever the page
// adds by embedding it.
type framed interface{ frame() *page }

func (p *page) frame() *page { return p }

// modelView is the line in the header that says who reads project
// descriptions and writes advice.
type modelView struct {
	State light
	Text  string
	Short string // the same in two words, for a narrow screen
}

// light is the look of the dot next to that line. The stylesheet has a
// class for each one that is not empty.
type light string

// What the dot can show.
const (
	lightNone light = ""     // no model: the rules answer
	lightLive light = "live" // a model answers
	lightOff  light = "off"  // a model is there, and its calls are made to fail
)

// parsePages reads the templates of every page.
func (s *Server) parsePages() (map[string]*template.Template, error) {
	pages := make(map[string]*template.Template, len(pageNames))
	for _, name := range pageNames {
		t, err := template.New("layout.html").Funcs(s.funcs()).ParseFS(templateFiles,
			"templates/layout.html", "templates/partials.html", "templates/"+name+".html")
		if err != nil {
			return nil, fmt.Errorf("web: reading the %s page: %w", name, err)
		}
		pages[name] = t
	}
	return pages, nil
}

// funcs are the functions a template can call: the words for hours, dates
// and counts that the rest of the service uses, and names from the catalog.
func (s *Server) funcs() template.FuncMap {
	return template.FuncMap{
		"hours":   phrase.Hours,
		"minutes": minutes,
		"date":    phrase.Date,
		"count":   phrase.Count,
		"when":    s.when,
		"asset":   s.asset,
	}
}

// render writes a page. The page is built in full before any of it is
// sent, so a template that fails never leaves half a page behind.
func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, name string, data framed) error {
	t, ok := s.pages[name]
	if !ok {
		return fmt.Errorf("web: there is no %s page", name)
	}
	f := data.frame()
	f.App = appName
	f.Model = s.modelView()
	f.Demo = s.demoView()
	if f.Here == "" {
		f.Here = "/"
		if r.Method == http.MethodGet {
			f.Here = r.URL.RequestURI()
		}
	}

	// A note says what the last action did, and is shown once: on the next
	// page the person opens. A browser also asks for things nobody looks
	// at, such as an icon at an address of its own choosing, or a page
	// with HEAD. Those answers leave the note where it is.
	if r.Method == http.MethodGet && status == http.StatusOK {
		f.Notes = pending(r)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return fmt.Errorf("web: writing the %s page: %w", name, err)
	}
	if len(f.Notes) > 0 {
		forget(w, r) // they are on a page now, and are shown once
	}

	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	// A page shows one person's plan as it stands right now.
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w) // a write that fails means the browser has gone
	return nil
}

// redirect sends the browser on to a page of this service after a form was
// handled. The browser asks for that page with GET, so loading it again
// repeats nothing.
func redirect(w http.ResponseWriter, r *http.Request, to string) {
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// when writes an instant the way the pages show one: the day and the time
// of day, in the time zone the service runs in.
func (s *Server) when(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	t = t.In(s.zone)
	return phrase.Date(planner.DayOf(t)) + ", " + t.Format("15:04")
}

// asset returns the address of a static file, with the version of the
// files in it: a browser may keep what it fetched for as long as the
// address stays the same.
func (s *Server) asset(name string) string {
	return "/static/" + name + "?v=" + s.version
}

// versionOf names the contents of a set of files in a few characters.
func versionOf(files fs.FS) (string, error) {
	sum := sha256.New()
	err := fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		fmt.Fprintf(sum, "%s %d\n", path, len(data))
		sum.Write(data)
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil))[:12], nil
}

// title writes a word with a capital letter, for a label.
func title(word string) string {
	if word == "" {
		return ""
	}
	return strings.ToUpper(word[:1]) + word[1:]
}

// levelBar is a level drawn as four segments: the ones a person has are
// filled, the ones still wanted are outlined.
type levelBar struct {
	Label    string // the same thing in words
	Segments []string
}

func barOf(have, want catalog.Level) levelBar {
	levels := catalog.Levels()
	bar := levelBar{Segments: make([]string, len(levels))}
	for i, l := range levels {
		switch {
		case l <= have:
			bar.Segments[i] = "have"
		case l <= want:
			bar.Segments[i] = "want"
		}
	}
	switch {
	case have == catalog.None:
		bar.Label = "Not known yet, " + want.String() + " wanted"
	case want > have:
		bar.Label = title(have.String()) + " now, " + want.String() + " wanted"
	default:
		bar.Label = title(have.String())
	}
	return bar
}

// levelOption is one choice of a list of levels on a form.
type levelOption struct {
	Value    string
	Label    string
	Selected bool
}

// levelOptions lists the levels a person can pick, with one of them chosen.
func levelOptions(chosen catalog.Level) []levelOption {
	levels := catalog.Levels()
	options := make([]levelOption, len(levels))
	for i, l := range levels {
		options[i] = levelOption{Value: l.String(), Label: title(l.String()), Selected: l == chosen}
	}
	return options
}

// ringView is progress drawn as part of a circle. The numbers are those of
// the circle in the path template: a radius of 56.
type ringView struct {
	Percent int
	Dash    string // the lengths of the drawn part and of the gap after it
}

func ringOf(plan *learning.PlanView) ringView {
	const around = 2 * math.Pi * 56
	return ringView{
		Percent: plan.Percent(),
		Dash:    fmt.Sprintf("%.1f %.1f", around*min(max(plan.Progress(), 0), 1), around),
	}
}
