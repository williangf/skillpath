package web

import (
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"net/http"
	"slices"
	"unicode/utf8"

	"github.com/williangf/skillpath/internal/learning"
)

// A note says what the last action did. It is written when a form is
// handled and read by the page the browser is sent to next, so it has to
// cross a redirect: it travels in a cookie that lives for that one hop.
//
// Nothing here is a secret or a decision. A note is text for the person who
// made the change, shown escaped like any other text, so a forged cookie
// does no more than show its forger a message of their own.
type note struct {
	Title   string   `json:"title"`
	Details []string `json:"details,omitzero"`
	Error   bool     `json:"error,omitzero"`
}

const (
	notesCookie = "learning-path-notes"

	// A browser keeps about 4096 bytes for a cookie, name and attributes
	// included. Notes that would not fit lose their last lines.
	maxNotes     = 3200
	maxNoteLine  = 320
	maxNoteLines = 6
)

// notesOf turns the outcome of a change into notes: what the change did
// and, when study days had gone by unused before it, what those did.
func notesOf(out learning.Outcome) []note {
	notes := []note{{Title: out.Event.Summary, Details: out.Event.Details}}
	if d := out.Drift; d != nil {
		notes = append(notes, note{Title: "Before that: " + d.Summary, Details: d.Details})
	}
	return notes
}

// refusal returns the note that tells a person why a change was not made,
// when the reason is one they can do something about.
func refusal(err error) (note, bool) {
	if invalid, ok := errors.AsType[*learning.InvalidError](err); ok {
		return note{Title: invalid.Reason, Error: true}, true
	}
	if errors.Is(err, learning.ErrAdvisor) {
		p := explain(err)
		return note{Title: p.Title, Details: []string{p.Message}, Error: true}, true
	}
	return note{}, false
}

// leave puts notes where the next page will find them.
func leave(w http.ResponseWriter, r *http.Request, notes ...note) {
	value := pack(notes)
	if value == "" {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     notesCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   60,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

// pending returns the notes left for the page being asked for.
func pending(r *http.Request) []note {
	c, err := r.Cookie(notesCookie)
	if err != nil {
		return nil
	}
	return unpack(c.Value)
}

// forget removes the notes once a page has shown them.
func forget(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     notesCookie,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

// pack writes notes as the value of a cookie, trimmed until they fit.
func pack(notes []note) string {
	trimmed := make([]note, len(notes))
	for i, n := range notes {
		n.Title = clip(n.Title, maxNoteLine)
		lines := make([]string, 0, min(len(n.Details), maxNoteLines))
		for _, line := range n.Details {
			if len(lines) == maxNoteLines {
				break
			}
			lines = append(lines, clip(line, maxNoteLine))
		}
		n.Details = lines
		trimmed[i] = n
	}

	for {
		data, err := json.Marshal(trimmed)
		if err != nil {
			return ""
		}
		if value := base64.RawURLEncoding.EncodeToString(data); len(value) <= maxNotes {
			return value
		}
		if !shed(trimmed) {
			return ""
		}
	}
}

// shed drops the last line of the note that has the most of them. It
// reports false when there is nothing left to drop.
func shed(notes []note) bool {
	longest := -1
	for i, n := range notes {
		if len(n.Details) > 0 && (longest < 0 || len(n.Details) > len(notes[longest].Details)) {
			longest = i
		}
	}
	if longest < 0 {
		return false
	}
	n := &notes[longest]
	n.Details = n.Details[:len(n.Details)-1]
	return true
}

// unpack reads what pack wrote. A cookie is input like any other: one that
// does not hold notes holds nothing.
func unpack(value string) []note {
	if len(value) > maxNotes {
		return nil
	}
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil
	}
	var notes []note
	if err := json.Unmarshal(data, &notes, json.RejectUnknownMembers(true)); err != nil {
		return nil
	}
	// A note without a title says nothing.
	return slices.DeleteFunc(notes, func(n note) bool { return n.Title == "" })
}

// clip cuts text to at most limit bytes without splitting a character, and
// marks the cut.
func clip(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	cut := limit - len("…")
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "…"
}
