package web_test

import (
	"crypto/tls"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// notesCookie is the cookie a note crosses a redirect in.
const notesCookie = "learning-path-notes"

func TestANoteCrossesOneRedirect(t *testing.T) {
	t.Parallel()

	t.Run("it travels in a cookie that scripts cannot read and that does not last", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		res := s.browser().post("/profiles/example", nil)
		if len(res.Set) != 1 {
			t.Fatalf("the answer sets %d cookies, want 1", len(res.Set))
		}
		c := res.Set[0]
		if c.Name != notesCookie || c.Path != "/" || c.MaxAge != 60 || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Secure {
			t.Errorf("the cookie is %+v, want %s for every page, for a minute, kept from scripts and from other sites", c, notesCookie)
		}
		if c.Value == "" || len(c.Value) > 3200 {
			t.Errorf("the cookie holds %d bytes, want some, and no more than fit in a cookie", len(c.Value))
		}
	})

	t.Run("over TLS it is sent over TLS only", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		b := s.browser()

		req := formRequest(t.Context(), "/profiles/example", "")
		req.TLS = &tls.ConnectionState{}
		res := b.send(req)
		if len(res.Set) != 1 || !res.Set[0].Secure {
			t.Fatalf("the cookie that carries the note: %+v, want one marked Secure", res.Set)
		}

		get := httptest.NewRequestWithContext(t.Context(), http.MethodGet, res.Header.Get("Location"), nil)
		get.TLS = &tls.ConnectionState{}
		page := b.send(get)
		if len(page.Set) != 1 || !page.Set[0].Secure || page.Set[0].MaxAge >= 0 {
			t.Errorf("the cookie that removes the note: %+v, want one marked Secure that has expired", page.Set)
		}
	})

	t.Run("the next page shows it once and removes it", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		b := s.browser()

		page, landed := b.submit("/profiles/example", nil)
		if len(page.notes()) != 1 {
			t.Fatalf("the page shows %d notes, want 1", len(page.notes()))
		}
		if len(page.Set) != 1 {
			t.Fatalf("the page sets %d cookies, want the one that removes the note", len(page.Set))
		}
		if c := page.Set[0]; c.Name != notesCookie || c.Path != "/" || c.MaxAge >= 0 || c.Value != "" || !c.HttpOnly {
			t.Errorf("the cookie that removes the note: %+v", c)
		}

		again := b.get(landed)
		if len(again.notes()) != 0 || len(again.Set) != 0 {
			t.Errorf("loaded again, the page shows %d notes and sets %d cookies, want none", len(again.notes()), len(again.Set))
		}
	})

	t.Run("an answer that is not a page leaves it for the next page", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		b := s.browser()

		res := b.post("/profiles/example", nil)
		for _, target := range []string{"/api/v1/skills", "/healthz", "/static/app.css"} {
			if other := b.get(target); other.Status != http.StatusOK || len(other.Set) != 0 {
				t.Errorf("GET %s: status %d, sets %d cookies; want 200 and the note left alone", target, other.Status, len(other.Set))
			}
		}
		if page := b.get(res.Header.Get("Location")); len(page.notes()) != 1 {
			t.Errorf("the page shows %d notes, want the one that was waiting", len(page.notes()))
		}
	})

	// A browser asks for more than the pages a person opens: an icon at an
	// address of its own choosing, a file for its developer tools, a page
	// with HEAD to see whether it changed. A note shown in one of those
	// answers would never be read.
	t.Run("an answer nobody reads leaves it for the next page", func(t *testing.T) {
		t.Parallel()
		s := newSite(t, setup{})
		b := s.browser()

		res := b.post("/profiles/example", nil)
		landed := res.Header.Get("Location")
		for _, target := range []string{"/favicon.ico", "/apple-touch-icon.png", "/.well-known/appspecific/com.chrome.devtools.json", "/nowhere"} {
			other := b.get(target)
			if other.Status != http.StatusNotFound || len(other.notes()) != 0 || len(other.Set) != 0 {
				t.Errorf("GET %s: status %d with %d notes and %d cookies; want 404 and the note left alone",
					target, other.Status, len(other.notes()), len(other.Set))
			}
		}
		head := b.send(httptest.NewRequestWithContext(t.Context(), http.MethodHead, landed, nil))
		if head.Status != http.StatusOK || len(head.Set) != 0 {
			t.Errorf("HEAD %s: status %d and %d cookies; want 200 and the note left alone", landed, head.Status, len(head.Set))
		}
		if page := b.get(landed); len(page.notes()) != 1 {
			t.Errorf("the page shows %d notes, want the one that was waiting", len(page.notes()))
		}
	})
}

// A cookie comes from the browser, so it is input like any other. One that
// does not hold notes holds nothing, and one that does is shown as text.
func TestANoteCookieIsOnlyText(t *testing.T) {
	t.Parallel()
	packed := func(json string) string { return base64.RawURLEncoding.EncodeToString([]byte(json)) }

	tests := []struct {
		name  string
		value string
		want  []shown
	}{
		{"what the service writes", packed(`[{"title":"Saved","details":["One.","Two."]},{"title":"Refused","error":true}]`),
			[]shown{{Title: "Saved", Details: []string{"One.", "Two."}}, {Title: "Refused", Error: true}}},
		{"not base64", "!!!", nil},
		{"base64 with padding", packed(`[{"title":"Saved"}]`) + "=", nil},
		{"not JSON", packed("Saved"), nil},
		{"one note where a list belongs", packed(`{"title":"Saved"}`), nil},
		{"a list of something else", packed(`["Saved"]`), nil},
		{"a member a note does not have", packed(`[{"title":"Saved","html":"<b>bold</b>"}]`), nil},
		{"a note without a title", packed(`[{"details":["One."]},{"title":"Kept"}]`), []shown{{Title: "Kept"}}},
		{"more than a cookie holds", packed(`[{"title":"` + strings.Repeat("x", 4000) + `"}]`), nil},
		{"markup", packed(`[{"title":"<script>alert(1)</script>","details":["<img src=x onerror=alert(1)>"]}]`),
			[]shown{{Title: "<script>alert(1)</script>", Details: []string{"<img src=x onerror=alert(1)>"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSite(t, setup{})
			b := s.browser()
			b.cookies[notesCookie] = &http.Cookie{Name: notesCookie, Value: tt.value}

			page := b.get("/")
			if page.Status != http.StatusOK {
				t.Fatalf("status %d, want %d", page.Status, http.StatusOK)
			}
			wantNotes(t, page, tt.want...)
			for _, markup := range []string{"<script>alert", "<img src=x", "<b>bold"} {
				if strings.Contains(page.Body, markup) {
					t.Errorf("the page holds %q as markup, and a note is text", markup)
				}
			}
		})
	}
}
