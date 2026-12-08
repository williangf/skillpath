package advisor

import (
	"cmp"
	"context"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
)

// Rules answers from the catalog alone, without a model. Its answers are
// plainer than a model's and always there: the same input gives the same
// answer, at once. Make one with [NewRules]; the zero value has no catalog
// to answer from.
type Rules struct {
	catalog  *catalog.Catalog
	phrases  []keyword // what holds the name of a skill and names none, the longest first
	keywords []keyword // every keyword of every skill, the longest first
	names    []keyword // skills under names the keywords leave out, the longest first
}

var _ learning.Advisor = (*Rules)(nil)

// keyword is a word or a few that name a skill.
type keyword struct {
	text  string
	skill catalog.SkillID // zero for a phrase that names no skill
	exact bool            // found only in the letters it is written in
}

// match is a place in a description where a skill is mentioned.
type match struct {
	skill catalog.SkillID
	at    int
	word  string
}

// candidate is a name that is also an ordinary word, at a place where its
// letters do not say which of the two it is.
type candidate struct {
	match
	asWritten bool // in the letters the catalog writes it in
}

// The most skills the rules read out of one description. A longer list
// would be a list of everything that was mentioned, not of what the project
// takes.
const maxMatches = 8

// Phrases that hold the name or a keyword of a skill and do not mean it,
// whatever the case of their letters A to Z. They take their place in a
// description before a skill can.
var notSkills = []string{
	"go live", "go-live", "go/no-go", "no-go", "go to market", "go-to-market", "go for it",
	"good to go", "ready to go", "on the go", "pay as you go", "pay-as-you-go", "to-go",
	"log in go", "logged in go", "sign in go", "signed in go", "check in go", "checked in go",
	"grab and go", "grab & go", "scan and go", "scan & go", "stop and go", "touch and go",
	"pokemon go", "pokémon go",
	"guard rails",
}

// Phrases that name no skill in small letters only: where somebody or
// something goes to. Written "in Go to the", with the capital, it is the
// language that something is written in, and so it is in "a tool in go to
// tail logs", which says what the tool is for.
var notSkillsInSmallLetters = []string{"in go to the", "in go to a", "with go to the", "with go to a"}

// Words that follow the name of a technology at the start of a sentence,
// and seldom the verb or the adjective that is spelled the same: "Go is",
// "Swift for", "Express backend", "Node services", "Flask handles". A word
// that names a skill itself, like API, needs no place here.
var afterName = []string{
	"is", "was", "as", "for",
	"app", "apps", "backend", "binary", "bot", "bots", "cli", "client", "clients", "code", "command", "crud",
	"database", "databases", "developer", "developers", "frontend", "function", "functions", "library",
	"middleware", "module", "modules", "package", "plugin", "project", "rewrite", "script", "scripts", "sdk",
	"server", "servers", "service", "services", "tool", "tools", "web", "worker", "workers",
	"can", "compiles", "handles", "has", "lets", "makes", "powers", "runs", "serves", "will",
}

// Words that a hyphen joins to the name of a technology: "Go-based".
var joinedOn = []string{"based", "powered"}

// Words that introduce a technology: "written in go", "an api with
// express", "learn swift", "we use flask".
var introduces = []string{"in", "with", "using", "use", "uses", "learn", "learning", "know", "knows"}

// Words that can follow any noun. After a name that was introduced as a
// technology they leave it one, where a noun would make it an adjective or
// a verb: "with express and mongo", and not "with express delivery". The
// words that follow a technology do the same.
var carriesOn = []string{"and", "or", "to", "with", "that", "which", "so", "because", "but", "instead"}

// Words that stand between two items of a list: "node and express", "rust
// vs go".
var joins = []string{"and", "or", "vs", "versus"}

// Marks that part the items of a list on one line.
var itemMarks = []string{" - ", " – ", " — ", " • ", " * ", " | "}

// Abbreviations whose full stop stands in the middle of a sentence.
var abbreviations = []string{"e.g.", "i.e.", "vs."}

// NewRules returns an advisor that works from c. It panics without a
// catalog, which is all the rules have to go by.
func NewRules(c *catalog.Catalog) *Rules {
	if c == nil {
		panic("advisor: NewRules needs a catalog")
	}
	r := &Rules{catalog: c}
	for _, phrase := range notSkills {
		r.phrases = append(r.phrases, keyword{text: phrase})
	}
	for _, phrase := range notSkillsInSmallLetters {
		r.phrases = append(r.phrases, keyword{text: phrase, exact: true})
	}
	for s := range c.Skills() {
		for _, k := range s.Keywords {
			r.keywords = append(r.keywords, keyword{text: k, skill: s.ID})
		}
		for _, name := range slices.Concat([]string{s.Name}, s.Aliases) {
			lower := lowerASCII(name)
			switch {
			case slices.Contains(s.Keywords, lower):
				// Found as a keyword already.
			case strings.Contains(name, " "):
				// Several words in a row are a name in any case, and have
				// to be looked for before a keyword takes one of them.
				r.keywords = append(r.keywords, keyword{text: lower, skill: s.ID})
			default:
				// A name the keywords leave out reads as an ordinary word
				// in lower case: go, swift, rest. Written the way the
				// catalog writes it, it is the skill.
				r.names = append(r.names, keyword{text: name, skill: s.ID})
			}
		}
	}
	// The longest first, so that "sql server" is taken before "sql" gets
	// to claim a part of it. Skills come in name order, which settles the
	// ties.
	longestFirst := func(a, b keyword) int { return cmp.Compare(len(b.text), len(a.text)) }
	slices.SortStableFunc(r.phrases, longestFirst)
	slices.SortStableFunc(r.keywords, longestFirst)
	slices.SortStableFunc(r.names, longestFirst)
	return r
}

// Interpret looks for skills in the title and the description: the
// catalog's keywords in any letters, and the names of skills written the
// way the catalog writes them. A name that is also an ordinary word, like
// Go or Express, counts in other letters and at the start of a sentence
// only when what stands around it says it is a technology. Every skill
// that is found is asked for at intermediate, the level of someone who can
// build a feature on their own: the rules can tell that a project uses a
// skill, not how deep it goes.
func (r *Rules) Interpret(ctx context.Context, project learning.Project) (learning.Interpretation, error) {
	// The work takes a moment whatever the text holds, so the context is
	// looked at once, before it starts.
	if err := ctx.Err(); err != nil {
		return learning.Interpretation{}, err
	}
	f := read(project)
	// The phrases that name nothing go first, whatever their length: "to-go
	// service" is no "go service".
	for _, k := range r.phrases {
		text := f.text
		if k.exact {
			text = f.written
		}
		for at := range occurrences(text, k.text) {
			f.claim(k, at)
		}
	}
	// A keyword of several words is written with hyphens as often as with
	// spaces: react-native, spring-boot, machine-learning.
	spaced := strings.ReplaceAll(f.text, "-", " ")
	for _, k := range r.keywords {
		text, word := f.text, k.text
		if strings.ContainsAny(word, " -") {
			text, word = spaced, strings.ReplaceAll(word, "-", " ")
		}
		for at := range occurrences(text, word) {
			// "Azure" and "DevOps" on a line each are two items of a list,
			// and not the one skill their words spell together.
			if !f.wholeLines(at, at+len(word)) {
				f.claim(k, at)
			}
		}
	}

	// A capital letter tells Go the language from go the verb, except at
	// the start of a sentence, of a line or of an item, where every word
	// has one, and in small letters, where none has. A name found there
	// waits until the rest is known.
	var waiting []candidate
	for _, n := range r.names {
		ordinary := ordinaryWord(n.text)
		for at := range occurrences(f.written, n.text) {
			if ordinary && f.opens(at) {
				waiting = append(waiting, candidate{skill: n.skill, at: at, word: n.text, asWritten: true})
				continue
			}
			f.claim(n, at)
		}
		if !ordinary {
			continue // an acronym in small letters is another word: rest, rag
		}
		for at := range occurrences(f.text, lowerASCII(n.text)) {
			if f.written[at:at+len(n.text)] != n.text {
				waiting = append(waiting, candidate{skill: n.skill, at: at, word: n.text})
			}
		}
	}
	// One name can speak for the next, as express does for node in "node,
	// express and mongo". What tells a name is the item right beside it and
	// nothing further off, so the names that wait are gone through in the
	// order they stand in, forwards and then backwards, until none more is
	// taken: a few rounds, however many of them wait.
	slices.SortStableFunc(waiting, func(a, b candidate) int { return cmp.Compare(a.at, b.at) })
	settled := make([]bool, len(waiting))
	settle := func(i int) bool {
		c := waiting[i]
		if settled[i] || !f.technology(c) {
			return false
		}
		f.claim(keyword{text: c.word, skill: c.skill}, c.at)
		settled[i] = true
		return true
	}
	for taken := true; taken; {
		taken = false
		for i := range waiting {
			taken = settle(i) || taken
		}
		for i := range slices.Backward(waiting) {
			taken = settle(i) || taken
		}
	}

	// In the order the description names them: what a person writes first
	// is usually what the project is about.
	matches := slices.SortedFunc(maps.Values(f.first), func(a, b match) int { return cmp.Compare(a.at, b.at) })
	out := learning.Interpretation{By: learning.Provenance{Source: learning.FromRules}}
	if found := len(matches); found > maxMatches {
		matches = matches[:maxMatches]
		// Nothing is left out without a word: the person can add the rest.
		out.By.Notice = fmt.Sprintf("The description mentions %d skills, and the first %d were taken.", found, maxMatches)
	}

	for _, m := range matches {
		where := "description"
		if m.at < f.title {
			where = "title"
		}
		// The reason quotes the person, not the keyword: REST API the way
		// they wrote it, and not rest api.
		found := f.written[m.at : m.at+len(m.word)]
		out.Targets = append(out.Targets, learning.Target{
			Skill:  m.skill,
			Level:  catalog.Intermediate,
			Reason: fmt.Sprintf("The %s mentions %q.", where, found),
		})
	}
	return out, nil
}

// finder reads one project.
type finder struct {
	written string  // the title and the description on one line
	text    string  // the same, byte for byte, with A to Z in lower case
	title   int     // where the title ends in them
	lines   []span  // the title and each line of the description
	marks   [][]int // for each of itemMarks, the places where it stands, in order
	taken   []bool  // the bytes a keyword, a name or a phrase has claimed
	named   []bool  // those of them that name a skill
	first   map[catalog.SkillID]match
}

// span is a stretch of a text, from one byte up to another.
type span struct{ start, end int }

// read lays a project out for looking through: the title, a full stop and
// the lines of the description, all on one line with one space between two
// words. The title and the description are two sentences, so no phrase
// reaches from the end of one into the start of the other.
func read(project learning.Project) *finder {
	var b strings.Builder
	var lines []span
	put := func(line string) {
		lines = append(lines, span{start: b.Len(), end: b.Len() + len(line)})
		b.WriteString(line)
	}

	title := oneLine(project.Title)
	if title != "" {
		put(title)
	}
	b.WriteString(". ")
	body := b.Len()
	for line := range strings.Lines(project.Description) {
		if line = oneLine(line); line == "" {
			continue
		}
		if b.Len() > body {
			b.WriteByte(' ')
		}
		put(line)
	}

	written := b.String()
	// Every place of every mark is found once, so that asking for the mark
	// next to a name does not mean reading its line again for each name.
	marks := make([][]int, len(itemMarks))
	for k, mark := range itemMarks {
		for from := 0; ; {
			i := strings.Index(written[from:], mark)
			if i < 0 {
				break
			}
			marks[k] = append(marks[k], from+i)
			from += i + 1
		}
	}
	return &finder{
		written: written,
		text:    lowerASCII(written),
		title:   len(title),
		lines:   lines,
		marks:   marks,
		taken:   make([]bool, len(written)),
		named:   make([]bool, len(written)),
		first:   make(map[catalog.SkillID]match),
	}
}

// claim records that k stands at a place in the description, unless
// something longer got there first.
func (f *finder) claim(k keyword, at int) {
	end := at + len(k.text)
	if slices.Contains(f.taken[at:end], true) {
		return
	}
	names := k.skill != 0
	for i := at; i < end; i++ {
		f.taken[i], f.named[i] = true, names
	}
	if !names {
		return
	}
	if m, seen := f.first[k.skill]; !seen || at < m.at {
		f.first[k.skill] = match{skill: k.skill, at: at, word: k.text}
	}
}

// opens reports whether the word at a place is the first of a sentence, of
// a line or of an item in a list: where a word has a capital whatever it
// is.
func (f *finder) opens(at int) bool {
	before := strings.TrimRight(f.written[:at], " \"'“‘([{")
	// The title and every line of the description start a sentence, full
	// stop or not. A line that breaks off behind a word that introduces a
	// technology goes on in the next one: "rewritten in" and then "Go".
	i, _ := slices.BinarySearchFunc(f.lines, len(before), func(l span, start int) int { return cmp.Compare(l.start, start) })
	if i < len(f.lines) && f.lines[i].start <= at && !f.introduced(at) {
		return true
	}
	// The sentence before may end inside a quote or a bracket: (like this.)
	closed := strings.TrimRight(before, "\"'”’)]}")
	switch last, _ := utf8.DecodeLastRuneInString(closed); last {
	case '.':
		return !abbreviated(f.text[:len(closed)])
	case '!', '?':
		return true
	}
	// A dash or a star with a space after it is the mark of a list item.
	// With no space it joins two words, as in "Kotlin-Go".
	mark, _ := utf8.DecodeLastRuneInString(before)
	return strings.ContainsRune("-*•–—", mark) && len(before) < at
}

// abbreviated reports whether the full stop a text ends in belongs to an
// abbreviation, and so ends no sentence.
func abbreviated(text string) bool {
	for _, short := range abbreviations {
		if head, ok := strings.CutSuffix(text, short); ok {
			if before, _ := utf8.DecodeLastRuneInString(head); !wordRune(before) {
				return true
			}
		}
	}
	return false
}

// technology reports whether a name that is also an ordinary word stands
// where the name of a technology does: alone on a line, in front of what
// follows a technology, or behind what introduces one. A hyphen that joins
// it to the word in front makes it part of that word, as in "to-go"; one
// that starts the line is the mark of an item.
func (f *finder) technology(c candidate) bool {
	if head, joined := strings.CutSuffix(f.written[:c.at], "-"); joined {
		if before, _ := utf8.DecodeLastRuneInString(head); wordRune(before) {
			return false
		}
	}
	end := c.at + len(c.word)
	return f.alone(c.match) || f.goesOn(end, c.asWritten) || f.comesAfter(c.at, end)
}

// line returns the title or the line of the description that a place is in.
func (f *finder) line(at int) span {
	// The first line that ends behind the place is the only one that can
	// hold it.
	i, _ := slices.BinarySearchFunc(f.lines, at, func(l span, at int) int { return cmp.Compare(l.end, at+1) })
	if i < len(f.lines) && f.lines[i].start <= at {
		return f.lines[i]
	}
	return span{start: at, end: at}
}

// wholeLines reports whether a stretch of the text is two lines or more,
// from the first word of one to the last word of another.
func (f *finder) wholeLines(start, end int) bool {
	first, last := f.line(start), f.line(end-1)
	return first != last && first.start == start && last.end == end
}

// markBefore returns the last place where the k-th of itemMarks stands
// within a stretch of the text.
func (f *finder) markBefore(k int, in span) (int, bool) {
	places := f.marks[k]
	i, _ := slices.BinarySearch(places, in.end-len(itemMarks[k])+1)
	if i == 0 || places[i-1] < in.start {
		return 0, false
	}
	return places[i-1], true
}

// markAfter returns the first place where the k-th of itemMarks stands
// within a stretch of the text.
func (f *finder) markAfter(k int, in span) (int, bool) {
	places := f.marks[k]
	i, _ := slices.BinarySearch(places, in.start)
	if i == len(places) || places[i]+len(itemMarks[k]) > in.end {
		return 0, false
	}
	return places[i], true
}

// alone reports whether a name is all there is of the title, of a line or
// of an item in a list. Nobody writes a verb there and nothing else.
func (f *finder) alone(m match) bool {
	l := f.line(m.at)
	before, after := span{start: l.start, end: m.at}, span{start: m.at + len(m.word), end: l.end}
	if after.start > after.end {
		return false // the name is in no line
	}
	// An item in the middle of a line ends at the next mark: "Python –
	// Flask – Postgres". The first one is no item until what follows it is
	// known: "Express - parcels in a day" names a product.
	for k, mark := range itemMarks {
		if i, found := f.markBefore(k, before); found {
			before.start = i + len(mark)
			if j, found := f.markAfter(k, after); found {
				after.end = j
			}
		}
	}
	// The mark of an item at the start of a line may be a number: "3. Go".
	// Both sides are read from the name outwards, which stops at the first
	// thing that is no mark.
	mark := f.written[before.start:before.end]
	if strings.TrimRight(mark, " -*•–—0123456789.)") != "" {
		return false
	}
	// A comma ends an item that has its mark in front of it. Behind a bare
	// name it leads on, and what it leads to says what the name is: "Swift,"
	// and then "secure payments" on the next line.
	ends := " .;:"
	if mark != "" || before.start > l.start {
		ends = " .,;:"
	}
	return strings.TrimLeft(f.written[after.start:after.end], ends) == ""
}

// goesOn reports whether the line goes on after a name the way it does
// after the name of a technology: with a version number, with another
// skill or a list of them, or, behind a name in the catalog's letters, with
// one of the words that follow a technology. The next line is another
// matter: the number that starts it is no version.
func (f *finder) goesOn(from int, asWritten bool) bool {
	at, end := f.skip(from), f.line(from-1).end
	if at >= end {
		return false
	}
	next, size := utf8.DecodeRuneInString(f.written[at:])
	switch {
	case unicode.IsDigit(next):
		return asWritten && f.version(at) // Node 20
	case strings.ContainsRune(",/+&", next):
		// A list of names goes on with a name: "Go, Gin and GORM", and
		// not "Swift, secure payments". The capital that starts the next
		// line is there whatever the word is.
		item := f.skip(at + size)
		first, _ := utf8.DecodeRuneInString(f.written[item:])
		return f.skillAt(item) || asWritten && item < end && unicode.IsUpper(first)
	case next == ':', at > from && strings.ContainsRune("-–—|", next):
		// A colon, or a dash that stands apart, puts the name in front of
		// what it is used with: "Go: REST API", "Go - Postgres - Redis".
		return f.skillAt(f.skip(at + size))
	case next == '(':
		inside, _ := utf8.DecodeRuneInString(f.written[at+size:])
		return asWritten && unicode.IsDigit(inside) // Go (1.22+)
	case next == '-':
		return slices.Contains(joinedOn, f.word(at+size)) // Go-based
	case next == '\'', next == '’':
		// A verb and an adjective own nothing: Go's standard library.
		return asWritten && f.word(at+size) == "s"
	}
	word := f.word(at)
	if slices.Contains(joins, word) {
		// Dart and Flutter, Go vs. Rust
		item := at + len(word)
		if word == "vs" && strings.HasPrefix(f.written[item:], ".") {
			item++
		}
		return f.skillAt(f.skip(item))
	}
	return f.skillAt(at) || asWritten && slices.Contains(afterName, word)
}

// version reports whether the number at a place reads like a version:
// digits and full stops, and then no letter and no hyphen. "Node 20" and
// "Go 1.27" do; "Express 24h" and "Swift 2-day" do not.
func (f *finder) version(at int) bool {
	rest := strings.TrimLeft(f.written[at:], "0123456789.")
	next, _ := utf8.DecodeRuneInString(rest)
	return !unicode.IsLetter(next) && next != '-'
}

// comesAfter reports whether what stands in front of a name says that it
// is a technology: a word that introduces one ("written in go"), or a list
// of skills that the name closes ("postgres, redis and go"). The name then
// has to end what is said there or be followed by a word that follows any
// noun. A verb or an adjective is followed by what it is about: "log in go
// home", "with express delivery".
func (f *finder) comesAfter(at, end int) bool {
	return (f.introduced(at) || f.listed(at)) && f.closes(end)
}

// introduced reports whether the word in front of a place is one that
// introduces a technology.
func (f *finder) introduced(at int) bool {
	return slices.Contains(introduces, lastWord(strings.TrimSuffix(f.text[:at], " ")))
}

// listed reports whether a skill stands in front of a place, with nothing
// but a comma, a sign or a word like "and" in between: the place is the
// next item of a list of skills.
func (f *finder) listed(at int) bool {
	before := strings.TrimRight(f.text[:at], " ")
	if last, size := utf8.DecodeLastRuneInString(before); strings.ContainsRune(",/+&", last) {
		before = before[:len(before)-size]
	} else {
		if short, cut := strings.CutSuffix(before, "vs."); cut {
			before = short + "vs"
		}
		word := lastWord(before)
		if !slices.Contains(joins, word) {
			return false
		}
		before = before[:len(before)-len(word)] // "redis and", "redis, and"
	}
	before = strings.TrimRight(before, " ,")
	return before != "" && f.named[len(before)-1]
}

// lastWord returns the letters a text ends in.
func lastWord(text string) string {
	return text[len(strings.TrimRightFunc(text, unicode.IsLetter)):]
}

// closes reports whether a name ends what is said about it: its line, or
// its part of a sentence up to the next mark. It also does when a word
// that follows any noun or any technology comes next.
func (f *finder) closes(end int) bool {
	rest := f.written[end:max(end, f.line(end-1).end)]
	said := strings.TrimLeft(rest, " ")
	next, _ := utf8.DecodeRuneInString(said)
	switch {
	case said == "":
		return true
	case next == '-':
		return len(said) < len(rest) // with no space it joins two words: "go-karting"
	case unicode.IsDigit(next):
		// A number with a full stop in it is a version, "in go 1.22", and
		// any other may count anything: "in go 2 minutes".
		number := said[:len(said)-len(strings.TrimLeft(said, "0123456789."))]
		return strings.Contains(strings.TrimRight(number, "."), ".") && f.version(end+len(rest)-len(said))
	case !unicode.IsLetter(next):
		return true
	}
	word := f.word(end + len(rest) - len(said))
	return slices.Contains(carriesOn, word) || slices.Contains(afterName, word)
}

// notLetter reports whether r is anything but a letter.
func notLetter(r rune) bool { return !unicode.IsLetter(r) }

// skip returns the first place from at where no space stands.
func (f *finder) skip(at int) int {
	for at < len(f.written) && f.written[at] == ' ' {
		at++
	}
	return at
}

// word returns the letters that stand at a place, in lower case.
func (f *finder) word(at int) string {
	rest := f.text[at:]
	if end := strings.IndexFunc(rest, notLetter); end >= 0 {
		rest = rest[:end]
	}
	return rest
}

// skillAt reports whether a keyword or a name of a skill stands at a place.
func (f *finder) skillAt(at int) bool {
	return at < len(f.named) && f.named[at]
}

// ordinaryWord reports whether a name is a single word with lower-case
// letters in it, like Go or Swift. An acronym is a name wherever it stands.
func ordinaryWord(name string) bool {
	return strings.IndexFunc(name, unicode.IsLower) >= 0
}

// oneLine puts text on one line, with one space between its words.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// lowerASCII puts the letters A to Z in lower case and leaves every other
// byte alone, so that a place in the result is the same place in s whatever
// s holds. The catalog's keywords are written in those letters.
func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

// occurrences yields every place where word stands in text as whole
// words: "java" is found in "java and sql", not in "javascript". A number
// may follow the word, as a version does in "HTML5" and "python3", unless
// the word ends in a number itself: "s3" is not found in "S30".
func occurrences(text, word string) iter.Seq[int] {
	return func(yield func(int) bool) {
		if word == "" {
			return // found everywhere, which is nowhere
		}
		numbered := unicode.IsDigit(rune(word[len(word)-1]))
		for from := 0; ; {
			i := strings.Index(text[from:], word)
			if i < 0 {
				return
			}
			at := from + i
			end := at + len(word)
			before, _ := utf8.DecodeLastRuneInString(text[:at])
			after, _ := utf8.DecodeRuneInString(text[end:])
			whole := !wordRune(before) && !spelled(after) && !(numbered && unicode.IsDigit(after))
			if whole && !yield(at) {
				return
			}
			from = end
		}
	}
}

// wordRune reports whether r can be part of the word that the letters
// beside it spell. The rune that marks the start or the end of the text, or
// a byte that is no text, cannot.
func wordRune(r rune) bool {
	return spelled(r) || unicode.IsDigit(r)
}

// spelled reports whether r is a letter of a script that sets its words
// apart with spaces. Chinese, Japanese, Korean and Thai do not: in
// "Kotlinで書く" the word Kotlin ends where the kana begin.
func spelled(r rune) bool {
	return unicode.IsLetter(r) && !unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul, unicode.Thai)
}

// Brief writes advice on a step from what the catalog knows about it: the
// level it leads to, what the person brings along, and what builds on it.
func (r *Rules) Brief(ctx context.Context, req learning.BriefRequest) (learning.Briefing, error) {
	if err := ctx.Err(); err != nil {
		return learning.Briefing{}, err
	}
	step := req.Step
	advice, ok := byLevel[step.To]
	if !ok {
		return learning.Briefing{}, fmt.Errorf("advisor: no advice for a step to %s", step.To)
	}
	skill, ok := r.catalog.Skill(step.Skill)
	if !ok {
		return learning.Briefing{}, fmt.Errorf("advisor: no advice for skill %d, which the catalog does not have", step.Skill)
	}
	name := skill.Name

	focus := []string{say(advice.focus, name)}
	if step.From > catalog.None {
		focus = append(focus, fmt.Sprintf("You are at %s already: skim what you know and put the time into what is new.", step.From))
	}
	if len(step.Credits) > 0 {
		focus = append(focus, r.carryOver(step.Credits[0]))
	}
	// Only a prerequisite is on the path because of another skill. What
	// the goal asks for, or the person added, is there for its own sake.
	if step.Origin == planner.Prerequisite && len(step.NeededBy) > 0 {
		focus = append(focus, fmt.Sprintf("It is on your path because %s builds on it, so start with the parts that %s uses.",
			r.catalog.Name(step.NeededBy[0]), r.catalog.Name(step.NeededBy[0])))
	}

	b := learning.Briefing{
		Skill: step.Skill, From: step.From, To: step.To,
		Focus:    strings.Join(focus, " "),
		DoneWhen: []string{step.To.Milestone()},
		By:       learning.Provenance{Source: learning.FromRules},
	}
	for _, line := range advice.practice {
		b.Practice = append(b.Practice, say(line, name))
	}
	for _, line := range advice.doneWhen {
		b.DoneWhen = append(b.DoneWhen, say(line, name))
	}
	return b, nil
}

// carryOver says what a skill the person already has takes off a step.
func (r *Rules) carryOver(c planner.Credit) string {
	have := "You know"
	if c.Planned {
		have = "By then you will know"
	}
	return fmt.Sprintf("%s %s, which covers part of the way. %s", have, r.catalog.Name(c.From), c.Note)
}

// say puts the name of a skill into a line of advice.
func say(line, skill string) string {
	return strings.ReplaceAll(line, "{skill}", skill)
}

// advice is what the rules have to say about reaching a level, whatever
// the skill.
type advice struct {
	focus    string
	practice []string
	doneWhen []string // on top of the level's own milestone
}

var byLevel = map[catalog.Level]advice{
	catalog.Beginner: {
		focus: "Get the core ideas and the vocabulary of {skill}. Follow one good introduction from start to finish before you open a second one.",
		practice: []string{
			"Work through the official getting-started guide for {skill} and type every example yourself.",
			"Change each example until it breaks, then fix it. That shows what every part is there for.",
			"Explain {skill} to a colleague in five minutes, without notes.",
		},
		doneWhen: []string{
			"You can say what {skill} is for, and name a case where you would not use it.",
		},
	},
	catalog.Intermediate: {
		focus: "Build something small and real with {skill}. Reading more will not get you to this level; finishing a feature on your own will.",
		practice: []string{
			"Build one small feature with {skill} from an empty folder, without a tutorial open.",
			"When it breaks, find the cause with the tools {skill} comes with before you search for the error message.",
			"Read the code of a well-known project that uses {skill} and note three things it does differently from you.",
		},
		doneWhen: []string{
			"You find the answer to a {skill} question in its official documentation faster than in a search engine.",
		},
	},
	catalog.Advanced: {
		focus: "Go for depth in {skill}: how it behaves under load and when things fail, and why its conventions are what they are.",
		practice: []string{
			"Take something you built with {skill} and make it ready for production: tests, error handling, logs, and a measured limit for what it can take.",
			"Have someone experienced review your {skill} code, and write down every comment you did not see coming.",
			"Pick a design decision in {skill} that you disagree with and read why it was made.",
		},
		doneWhen: []string{
			"You can review a colleague's {skill} code and give reasons for every change you ask for.",
		},
	},
	catalog.Expert: {
		focus: "At this level {skill} is learned by deciding and by teaching: design with it, defend the design, and help others get better at it.",
		practice: []string{
			"Design a system around {skill}, write the design down and have it challenged by people who will run it.",
			"Teach {skill}: a workshop, a written guide, or mentoring someone through this same path.",
			"Fix a bug or improve the documentation in {skill} itself or in a library people build on.",
		},
		doneWhen: []string{
			"People bring you the {skill} problems they could not solve, and you can usually say where to look.",
		},
	},
}
