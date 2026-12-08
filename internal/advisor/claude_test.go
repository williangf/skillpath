package advisor_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/williangf/skillpath/internal/advisor"
	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
)

// What must never show up in an error or in a log: the key, what the
// person wrote, what the model wrote, what the API says about a request,
// and what follows the host in the API's address.
const (
	testKey      = "key-for-tests"
	theirWords   = "a marker in the person's words"
	modelsWords  = "a marker in the model's words"
	apisWords    = "a marker in the API's message"
	addressWords = "a-marker-in-the-address"
)

// aProject is a description with the person's marker in it.
var aProject = learning.Project{
	Title:       "Fleet tracker",
	Description: "A REST API in Go with PostgreSQL that keeps the positions of delivery vans, " + theirWords + ".",
}

// api stands in for the Messages API. It answers every request the way a
// test tells it to and keeps what it was sent.
type api struct {
	url string

	mu   sync.Mutex
	sent []request
}

type request struct {
	path   string
	header http.Header
	body   string
}

// serve starts an API that answers with answer.
func serve(t *testing.T, answer http.HandlerFunc) *api {
	t.Helper()
	a := &api{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The body is read to its end before anything else: only then
		// does a server notice that its client has gone.
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("reading the request: %v", err)
		}
		a.mu.Lock()
		a.sent = append(a.sent, request{path: r.URL.Path, header: r.Header.Clone(), body: string(body)})
		a.mu.Unlock()
		answer(w, r)
	}))
	t.Cleanup(srv.Close)
	a.url = srv.URL
	return a
}

// requests returns what the API was sent so far.
func (a *api) requests() []request {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.sent)
}

// only returns the one request a test expects the API to have been sent.
func (a *api) only(t *testing.T) request {
	t.Helper()
	sent := a.requests()
	if len(sent) != 1 {
		t.Fatalf("the API was sent %d requests, want 1: a question is asked once", len(sent))
	}
	return sent[0]
}

// claude returns an advisor that asks the API at a.
func (a *api) claude(t *testing.T, c *catalog.Catalog, log *slog.Logger) *advisor.Claude {
	t.Helper()
	m, err := advisor.NewClaude(c, advisor.ClaudeConfig{Key: testKey, Model: "claude-test-1", BaseURL: a.url, Log: log})
	if err != nil {
		t.Fatalf("NewClaude() error: %v", err)
	}
	return m
}

// saying answers with a message in which the model says text and stops for
// the given reason.
func saying(text, stop string) http.HandlerFunc {
	return answering(http.StatusOK, map[string]any{
		"id": "msg_test", "type": "message", "role": "assistant", "model": "claude-test-1",
		"content":     []any{map[string]any{"type": "text", "text": text}},
		"stop_reason": stop, "stop_sequence": nil,
		"usage": map[string]any{"input_tokens": 120, "output_tokens": 45},
	})
}

// refusing answers with a status and the error the API sends with it.
func refusing(status int, kind string) http.HandlerFunc {
	return answering(status, map[string]any{
		"type":       "error",
		"error":      map[string]any{"type": kind, "message": "No: " + apisWords + "."},
		"request_id": "req_test_1",
	})
}

// answering answers with a status and a JSON body, under the request ID the
// API gives every answer.
func answering(status int, body map[string]any) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Request-Id", "req_test_1")
		w.WriteHeader(status)
		if err := json.MarshalWrite(w, body); err != nil {
			panic(err) // a mistake in the test itself
		}
	}
}

// hanging never answers: it waits until the client has gone.
func hanging(_ http.ResponseWriter, r *http.Request) {
	<-r.Context().Done()
}

// field returns the value at a path of object member names in a JSON text.
func field(t *testing.T, text string, path ...string) any {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		t.Fatalf("the request body is not JSON: %v", err)
	}
	for i, name := range path {
		object, ok := value.(map[string]any)
		if !ok {
			t.Fatalf("the request body has no object at %q", path[:i])
		}
		value = object[name]
	}
	return value
}

// asked returns the text of the system prompt and of the question in a
// request.
func asked(t *testing.T, r request) (system, question string) {
	t.Helper()
	var body struct {
		System []struct {
			Text string `json:"text"`
		} `json:"system"`
		Messages []struct {
			Role    string `json:"role"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal([]byte(r.body), &body); err != nil {
		t.Fatalf("the request body is not a message request: %v", err)
	}
	if len(body.System) != 1 || len(body.Messages) != 1 || body.Messages[0].Role != "user" || len(body.Messages[0].Content) != 1 {
		t.Fatalf("the request has %d system blocks and %d messages, want one of each, the message from the user", len(body.System), len(body.Messages))
	}
	return body.System[0].Text, body.Messages[0].Content[0].Text
}

// leaksNothing checks that a text is free of everything that must stay out
// of errors and logs.
func leaksNothing(t *testing.T, what, text string) {
	t.Helper()
	for _, secret := range []string{testKey, theirWords, modelsWords, apisWords, addressWords} {
		if strings.Contains(text, secret) {
			t.Errorf("%s repeats %q:\n%s", what, secret, text)
		}
	}
}

// reason returns why a call failed, and fails the test when the error is
// not a failure of the model.
func reason(t *testing.T, err error) advisor.Reason {
	t.Helper()
	f, ok := errors.AsType[*advisor.Failure](err)
	if !ok {
		t.Fatalf("error = %v, want a *advisor.Failure", err)
	}
	return f.Reason
}

func TestNewClaude(t *testing.T) {
	t.Parallel()
	c := load(t)

	for _, key := range []string{"", "  \n"} {
		if m, err := advisor.NewClaude(c, advisor.ClaudeConfig{Key: key}); err == nil {
			t.Errorf("NewClaude() with the key %q = %v, want an error: a model needs a key", key, m)
		}
	}

	// A key that cannot be a key and an address that cannot be one are
	// refused here, and not at every question. The error repeats neither.
	refused := map[string]advisor.ClaudeConfig{
		"a key file with two lines":           {Key: testKey + "\n" + testKey},
		"a key with the words around it":      {Key: "the key is " + testKey},
		"a key with a space after it":         {Key: testKey + " "},
		"a key with a byte no text has":       {Key: testKey + "\x00"},
		"a key with a letter beyond ASCII":    {Key: testKey + "é"},
		"an address with no scheme":           {Key: testKey, BaseURL: "localhost:4700/" + addressWords},
		"an address with no host":             {Key: testKey, BaseURL: "https:///" + addressWords},
		"an address of another protocol":      {Key: testKey, BaseURL: "ftp://models.example.com/" + addressWords},
		"an address that is no address":       {Key: testKey, BaseURL: "http://not an address/" + addressWords},
		"an address with a port and no host":  {Key: testKey, BaseURL: "http://:8080/" + addressWords},
		"an address with a port that is none": {Key: testKey, BaseURL: "http://models.example.com:99999/" + addressWords},
	}
	for name, cfg := range refused {
		m, err := advisor.NewClaude(c, cfg)
		if err == nil {
			t.Errorf("%s: NewClaude() = %v, want an error", name, m)
			continue
		}
		leaksNothing(t, name+": the error", err.Error())
	}
	for _, address := range []string{"http://127.0.0.1:4700", "https://models.example.com/gateway/anthropic/"} {
		if _, err := advisor.NewClaude(c, advisor.ClaudeConfig{Key: testKey, BaseURL: address}); err != nil {
			t.Errorf("NewClaude() with the address %s: %v", address, err)
		}
	}

	m, err := advisor.NewClaude(c, advisor.ClaudeConfig{Key: testKey})
	if err != nil {
		t.Fatalf("NewClaude() error: %v", err)
	}
	if got := m.Model(); got != advisor.DefaultModel {
		t.Errorf("Model() = %q, want the default, %q", got, advisor.DefaultModel)
	}
	m, err = advisor.NewClaude(c, advisor.ClaudeConfig{Key: testKey, Model: "claude-test-1"})
	if err != nil {
		t.Fatalf("NewClaude() error: %v", err)
	}
	if got := m.Model(); got != "claude-test-1" {
		t.Errorf("Model() = %q, want the model that was asked for", got)
	}
}

func TestClaudeInterpret(t *testing.T) {
	t.Parallel()
	c := load(t)
	a := serve(t, saying(`{"title": "Van positions",
		"skills": [
			{"skill": "Golang", "level": "advanced", "reason": "The service is written in Go."},
			{"skill": "PostgreSQL", "level": "intermediate", "reason": "Positions are kept in PostgreSQL."}
		]}`, "end_turn"))

	got, err := a.claude(t, c, nil).Interpret(t.Context(), aProject)
	if err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	want := learning.Interpretation{
		Title: "Van positions",
		Targets: []learning.Target{
			{Skill: id(t, c, "Golang"), Level: catalog.Advanced, Reason: "The service is written in Go."},
			{Skill: id(t, c, "PostgreSQL"), Level: catalog.Intermediate, Reason: "Positions are kept in PostgreSQL."},
		},
		By: learning.Provenance{Source: learning.FromModel, Model: "claude-test-1"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Interpret() =\n%+v\nwant\n%+v", got, want)
	}

	// What went to the API: the key, the model, the person's words, and a
	// shape for the answer that lets the model name the catalog's skills
	// and no others.
	r := a.only(t)
	if r.path != "/v1/messages" {
		t.Errorf("the request went to %q, want /v1/messages", r.path)
	}
	if credentials := r.header.Get("X-Api-Key") + r.header.Get("Authorization"); !strings.Contains(credentials, testKey) {
		t.Error("the request does not carry the key")
	}
	if got := field(t, r.body, "model"); got != "claude-test-1" {
		t.Errorf("the request asks the model %v, want claude-test-1", got)
	}
	system, question := asked(t, r)
	if !strings.Contains(system, "You read the description of a software project") {
		t.Errorf("the model is not told to read a project:\n%s", system)
	}
	for _, l := range catalog.Levels() {
		if !strings.Contains(system, "- "+l.String()+": "+l.Milestone()) {
			t.Errorf("the model is not told what %s means", l)
		}
	}
	for _, part := range []string{aProject.Title, aProject.Description} {
		if !strings.Contains(question, part) {
			t.Errorf("the question does not hold %q:\n%s", part, question)
		}
	}
	if strings.Contains(system, theirWords) {
		t.Error("the person's words are in the system prompt, where the model takes them for instructions")
	}

	names, _ := field(t, r.body, "output_config", "format", "schema", "properties", "skills", "items", "properties", "skill", "enum").([]any)
	var choice []string
	for _, n := range names {
		choice = append(choice, n.(string))
	}
	var all []string
	for s := range c.Skills() {
		all = append(all, s.Name)
	}
	slices.Sort(choice)
	slices.Sort(all)
	if !slices.Equal(choice, all) {
		t.Errorf("the model may choose from %d names, want the %d skills of the catalog and nothing else", len(choice), len(all))
	}
	levels := field(t, r.body, "output_config", "format", "schema", "properties", "skills", "items", "properties", "level", "enum")
	if want := []any{"beginner", "intermediate", "advanced", "expert"}; !reflect.DeepEqual(levels, want) {
		t.Errorf("the model may choose from the levels %v, want %v", levels, want)
	}
	closed(t, field(t, r.body, "output_config", "format", "schema"), "skills", "title")
	closed(t, field(t, r.body, "output_config", "format", "schema", "properties", "skills", "items"), "level", "reason", "skill")

	// A person is waiting: the model is asked to be quick, and an answer
	// that needs more room than a long one takes has gone wrong.
	if got := field(t, r.body, "output_config", "effort"); got != "low" {
		t.Errorf("the model is asked for the effort %v, want low", got)
	}
	if got := field(t, r.body, "max_tokens"); got != float64(4096) {
		t.Errorf("the answer may take %v tokens, want 4096", got)
	}
}

// closed checks that the schema of an object asks for exactly the members
// named and allows no others.
func closed(t *testing.T, schema any, members ...string) {
	t.Helper()
	object, _ := schema.(map[string]any)
	if object["type"] != "object" || object["additionalProperties"] != false {
		t.Errorf("the shape %v is not an object closed to members it does not name", schema)
	}
	var required []string
	for _, name := range object["required"].([]any) {
		required = append(required, name.(string))
	}
	properties, _ := object["properties"].(map[string]any)
	if !slices.Equal(required, members) || len(properties) != len(members) {
		t.Errorf("the shape asks for %v of its %d members, want all of %v", required, len(properties), members)
	}
}

// These models think before they answer, and what they thought comes back
// in front of the answer. Only the answer is read.
func TestClaudeReadsTheAnswerAndNotTheThinking(t *testing.T) {
	t.Parallel()
	c := load(t)
	a := serve(t, answering(http.StatusOK, map[string]any{
		"id": "msg_test", "type": "message", "role": "assistant", "model": "claude-test-1",
		"content": []any{
			map[string]any{"type": "thinking", "thinking": "Go, clearly. {\"title\": \"A thought\"}", "signature": "sig"},
			map[string]any{"type": "text", "text": `{"title": "Van positions", "skills": [`},
			map[string]any{"type": "text", "text": `{"skill": "Golang", "level": "advanced", "reason": "The service is written in Go."}]}`},
		},
		"stop_reason": "end_turn", "stop_sequence": nil,
		"usage": map[string]any{"input_tokens": 120, "output_tokens": 45},
	}))

	got, err := a.claude(t, c, nil).Interpret(t.Context(), aProject)
	if err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	want := []learning.Target{{Skill: id(t, c, "Golang"), Level: catalog.Advanced, Reason: "The service is written in Go."}}
	if got.Title != "Van positions" || !reflect.DeepEqual(got.Targets, want) {
		t.Errorf("Interpret() = %q, %+v\nwant the answer that follows the thinking: \"Van positions\", %+v", got.Title, got.Targets, want)
	}
}

// The shape of the answer is asked for, and still what comes back is read
// as text from outside.
func TestClaudeInterpretKeepsWhatTheCatalogHas(t *testing.T) {
	t.Parallel()
	c := load(t)
	a := serve(t, saying(`{"title": "", "skills": [
		{"skill": "COBOL", "level": "advanced", "reason": "Not in the catalog."},
		{"skill": "Docker", "level": "guru", "reason": "No such level."},
		{"skill": "Linux", "level": "none", "reason": "Nothing to learn."},
		{"skill": "Golang", "level": "beginner", "reason": "Kept."},
		{"skill": "postgres", "level": "Expert", "reason": "Kept under the name the catalog knows it by."}
	]}`, "end_turn"))

	got, err := a.claude(t, c, nil).Interpret(t.Context(), aProject)
	if err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	want := []learning.Target{
		{Skill: id(t, c, "Golang"), Level: catalog.Beginner, Reason: "Kept."},
		{Skill: id(t, c, "PostgreSQL"), Level: catalog.Expert, Reason: "Kept under the name the catalog knows it by."},
	}
	if !reflect.DeepEqual(got.Targets, want) {
		t.Errorf("Interpret() targets =\n%+v\nwant\n%+v", got.Targets, want)
	}
}

func TestClaudeBrief(t *testing.T) {
	t.Parallel()
	c := load(t)
	golang, typescript, javascript, services := id(t, c, "Golang"), id(t, c, "TypeScript"), id(t, c, "JavaScript"), id(t, c, "Go HTTP Services")
	step := planner.Step{
		Skill: golang, From: catalog.Beginner, To: catalog.Intermediate,
		Origin: planner.FromGoal,
		Base:   80 * time.Hour, Effort: 54 * time.Hour,
		Credits: []planner.Credit{
			{From: typescript, Level: catalog.Advanced, Share: 0.25, Note: "Static types carry over; goroutines do not."},
			{From: javascript, Level: catalog.Intermediate, Planned: true, Share: 0.1, Note: "Closures carry over."},
		},
	}

	tests := []struct {
		name   string
		origin planner.Origin
		needed []catalog.SkillID
		why    string
	}{
		{"the goal asks for it", planner.FromGoal, nil, "what they are working towards asks for it"},
		{"the person added it", planner.FromPerson, nil, "they added it themselves"},
		{"another skill builds on it", planner.Prerequisite, []catalog.SkillID{services}, "Go HTTP Services builds on it"},
		{"a prerequisite of nothing that is named", planner.Prerequisite, nil, "what they are working towards asks for it"},
		{"the goal asks for it, and another skill builds on it as well", planner.FromGoal, []catalog.SkillID{services}, "what they are working towards asks for it"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := serve(t, saying(`{
				"focus": "Skim the syntax and spend the time on goroutines.",
				"practice": ["Port one of your Express handlers to net/http.", "Write a worker pool."],
				"done_when": ["You can explain a data race you fixed."]
			}`, "end_turn"))
			step := step
			step.Origin, step.NeededBy = tt.origin, tt.needed

			got, err := a.claude(t, c, nil).Brief(t.Context(), learning.BriefRequest{Goal: "Fleet tracker, " + theirWords, Step: step})
			if err != nil {
				t.Fatalf("Brief() error: %v", err)
			}
			want := learning.Briefing{
				Skill: golang, From: catalog.Beginner, To: catalog.Intermediate,
				Focus:    "Skim the syntax and spend the time on goroutines.",
				Practice: []string{"Port one of your Express handlers to net/http.", "Write a worker pool."},
				DoneWhen: []string{"You can explain a data race you fixed."},
				By:       learning.Provenance{Source: learning.FromModel, Model: "claude-test-1"},
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Brief() =\n%+v\nwant\n%+v", got, want)
			}

			// The model is told what the plan knows about the step.
			system, question := asked(t, a.only(t))
			for _, part := range []string{
				"Fleet tracker, " + theirWords,
				"Golang", "beginner", "intermediate", catalog.Intermediate.Milestone(), "54h",
				"TypeScript at advanced, known today. Static types carry over; goroutines do not.",
				"JavaScript at intermediate, learned earlier on this path. Closures carry over.",
				tt.why,
			} {
				if !strings.Contains(question, part) {
					t.Errorf("the question does not say %q:\n%s", part, question)
				}
			}
			if strings.Contains(system, theirWords) {
				t.Error("the person's words are in the system prompt, where the model takes them for instructions")
			}
			// It is asked for advice, in the three parts advice has.
			if !strings.Contains(system, "You mentor a software developer") {
				t.Errorf("the model is not told to write advice:\n%s", system)
			}
			closed(t, field(t, a.only(t).body, "output_config", "format", "schema"), "done_when", "focus", "practice")
		})
	}
}

func TestClaudeBriefForAStepNothingShortens(t *testing.T) {
	t.Parallel()
	c := load(t)
	a := serve(t, saying(`{"focus": "Start with the tour.", "practice": [], "done_when": []}`, "end_turn"))
	step := planner.Step{Skill: id(t, c, "Rust"), To: catalog.Beginner, Origin: planner.FromGoal, Effort: 30 * time.Hour}

	if _, err := a.claude(t, c, nil).Brief(t.Context(), learning.BriefRequest{Goal: "Systems work", Step: step}); err != nil {
		t.Fatalf("Brief() error: %v", err)
	}
	_, question := asked(t, a.only(t))
	for _, part := range []string{"From level: none", "nothing they know shortens this step"} {
		if !strings.Contains(question, part) {
			t.Errorf("the question does not say %q:\n%s", part, question)
		}
	}
}

// An answer arrived, and it is not one: each kind is a failure with its
// reason, and none of them repeats what the model wrote.
func TestClaudeAnswersThatAreNoAnswer(t *testing.T) {
	t.Parallel()
	c := load(t)
	refusal := answering(http.StatusOK, map[string]any{
		"id": "msg_test", "type": "message", "role": "assistant", "model": "claude-test-1",
		"content":     []any{map[string]any{"type": "text", "text": "I cannot help with " + modelsWords + "."}},
		"stop_reason": "refusal", "stop_sequence": nil,
		"stop_details": map[string]any{"type": "refusal", "category": "cyber", "explanation": "Because of " + modelsWords + "."},
		"usage":        map[string]any{"input_tokens": 120, "output_tokens": 45},
	})
	nothing := answering(http.StatusOK, map[string]any{
		"id": "msg_test", "type": "message", "role": "assistant", "model": "claude-test-1",
		"content": []any{}, "stop_reason": "end_turn", "stop_sequence": nil,
		"usage": map[string]any{"input_tokens": 120, "output_tokens": 0},
	})
	null := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, "null")
	}
	golang := `{"title": "T", "skills": [{"skill": "Golang", "level": "advanced", "reason": "` + modelsWords + `"}]}`

	tests := []struct {
		name   string
		answer http.HandlerFunc
		want   advisor.Reason
		says   string // what the error has to say, for whoever reads the log
	}{
		{"a body that says null", null, advisor.Unusable, "agreed shape"},
		{"prose where JSON was asked for", saying("Sure! The project needs Go, see "+modelsWords+".", "end_turn"), advisor.Unusable, "agreed shape"},
		{"JSON of another shape", saying(`{"skills": "Golang and `+modelsWords+`"}`, "end_turn"), advisor.Unusable, "agreed shape"},
		{"JSON that stops half way", saying(`{"title": "T", "skills": [{"skill": "Gol`, "end_turn"), advisor.Unusable, "agreed shape"},
		{"no text at all", nothing, advisor.Unusable, "agreed shape"},
		{"no skills", saying(`{"title": "`+modelsWords+`", "skills": []}`, "end_turn"), advisor.Unusable, "no skill of the catalog"},
		{"only skills the catalog does not have", saying(`{"title": "T", "skills": [{"skill": "`+modelsWords+`", "level": "advanced", "reason": "r"}]}`, "end_turn"), advisor.Unusable, "no skill of the catalog"},
		{"cut short by the token limit", saying(golang, "max_tokens"), advisor.Unusable, "stopped early (max_tokens)"},
		{"a turn that is not over", saying(golang, "pause_turn"), advisor.Unusable, "stopped early (pause_turn)"},
		{"a refusal", refusal, advisor.Refused, "refusal (category cyber)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := serve(t, tt.answer)

			got, err := a.claude(t, c, nil).Interpret(t.Context(), aProject)
			if err == nil {
				t.Fatalf("Interpret() = %+v, want an error", got)
			}
			if !reflect.DeepEqual(got, learning.Interpretation{}) {
				t.Errorf("Interpret() = %+v with an error, want the zero value", got)
			}
			if r := reason(t, err); r != tt.want {
				t.Errorf("the reason is %q, want %q", r, tt.want)
			}
			if !strings.Contains(err.Error(), tt.says) {
				t.Errorf("the error does not say %s: %v", tt.says, err)
			}
			leaksNothing(t, "the error", err.Error())
			a.only(t)
		})
	}
}

func TestClaudeAdviceThatIsNoAdvice(t *testing.T) {
	t.Parallel()
	c := load(t)
	step := planner.Step{Skill: id(t, c, "Golang"), To: catalog.Intermediate, Origin: planner.FromGoal}

	tests := []struct {
		name   string
		answer http.HandlerFunc
		says   string
	}{
		{"prose where JSON was asked for", saying("Here is my advice: "+modelsWords, "end_turn"), "agreed shape"},
		{"a list where text was asked for", saying(`{"focus": ["`+modelsWords+`"], "practice": [], "done_when": []}`, "end_turn"), "agreed shape"},
		{"nothing but white space", saying(`{"focus": "  ", "practice": ["", "\n"], "done_when": []}`, "end_turn"), "empty"},
		{"cut short by the token limit", saying(`{"focus": "`+modelsWords+`", "practice": [], "done_when": []}`, "max_tokens"), "stopped early (max_tokens)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := serve(t, tt.answer)

			got, err := a.claude(t, c, nil).Brief(t.Context(), learning.BriefRequest{Goal: "Fleet tracker", Step: step})
			if err == nil {
				t.Fatalf("Brief() = %+v, want an error", got)
			}
			if !reflect.DeepEqual(got, learning.Briefing{}) {
				t.Errorf("Brief() = %+v with an error, want the zero value", got)
			}
			if r := reason(t, err); r != advisor.Unusable {
				t.Errorf("the reason is %q, want %q", r, advisor.Unusable)
			}
			if !strings.Contains(err.Error(), tt.says) {
				t.Errorf("the error does not say %s: %v", tt.says, err)
			}
			leaksNothing(t, "the error", err.Error())
		})
	}
}

// The API turned the request down or could not serve it. The reason follows
// the status, the error says enough to look the request up, and nothing of
// the API's message, which may quote the request.
func TestClaudeWhenTheAPIRefuses(t *testing.T) {
	t.Parallel()
	c := load(t)

	tests := []struct {
		status int
		kind   string
		want   advisor.Reason
	}{
		{http.StatusBadRequest, "invalid_request_error", advisor.Rejected},
		{http.StatusUnauthorized, "authentication_error", advisor.Rejected},
		{http.StatusPaymentRequired, "billing_error", advisor.Rejected},
		{http.StatusForbidden, "permission_error", advisor.Rejected},
		{http.StatusNotFound, "not_found_error", advisor.Rejected},
		{http.StatusRequestEntityTooLarge, "request_too_large", advisor.Rejected},
		{http.StatusTooManyRequests, "rate_limit_error", advisor.RateLimited},
		{http.StatusInternalServerError, "api_error", advisor.Overloaded},
		{http.StatusGatewayTimeout, "timeout_error", advisor.Overloaded},
		{529, "overloaded_error", advisor.Overloaded},
	}
	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			t.Parallel()
			a := serve(t, refusing(tt.status, tt.kind))
			m := a.claude(t, c, nil)

			_, err := m.Interpret(t.Context(), aProject)
			if r := reason(t, err); r != tt.want {
				t.Errorf("Interpret() failed with the reason %q, want %q", r, tt.want)
			}
			for _, part := range []string{strconv.Itoa(tt.status), tt.kind, "req_test_1"} {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("the error does not say %q: %v", part, err)
				}
			}
			leaksNothing(t, "the error", err.Error())
			a.only(t) // and no second try

			step := planner.Step{Skill: id(t, c, "Golang"), To: catalog.Intermediate}
			_, err = m.Brief(t.Context(), learning.BriefRequest{Goal: aProject.Title, Step: step})
			if r := reason(t, err); r != tt.want {
				t.Errorf("Brief() failed with the reason %q, want %q", r, tt.want)
			}
		})
	}
}

func TestClaudeWhenNothingAnswers(t *testing.T) {
	t.Parallel()
	c := load(t)

	t.Run("a page that is no answer of the API", func(t *testing.T) {
		t.Parallel()
		a := serve(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "<html>The gateway says: "+apisWords+"</html>")
		})
		_, err := a.claude(t, c, nil).Interpret(t.Context(), aProject)
		if r := reason(t, err); r != advisor.Unreachable {
			t.Errorf("the reason is %q, want %q", r, advisor.Unreachable)
		}
		leaksNothing(t, "the error", err.Error())
	})

	t.Run("an answer of the API that breaks off", func(t *testing.T) {
		t.Parallel()
		a := serve(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"id": "msg_test", "type": "message", "content": [{"type": "text", "text": "`+modelsWords)
		})
		_, err := a.claude(t, c, nil).Interpret(t.Context(), aProject)
		if r := reason(t, err); r != advisor.Unreachable {
			t.Errorf("the reason is %q, want %q", r, advisor.Unreachable)
		}
		leaksNothing(t, "the error", err.Error())
	})

	t.Run("nobody listens at the address", func(t *testing.T) {
		t.Parallel()
		gone := httptest.NewServer(http.NotFoundHandler())
		gone.Close()
		m, err := advisor.NewClaude(c, advisor.ClaudeConfig{Key: testKey, BaseURL: gone.URL})
		if err != nil {
			t.Fatalf("NewClaude() error: %v", err)
		}
		_, err = m.Interpret(t.Context(), aProject)
		if r := reason(t, err); r != advisor.Unreachable {
			t.Errorf("the reason is %q, want %q", r, advisor.Unreachable)
		}
		if host := strings.TrimPrefix(gone.URL, "http://"); !strings.Contains(err.Error(), host) {
			t.Errorf("the error does not name the address that was tried, %s: %v", host, err)
		}
		leaksNothing(t, "the error", err.Error())
	})

	// Two failures whose error the network code writes with the whole
	// address in it, behind a gateway whose address says more than a host.
	behindAGateway := func(t *testing.T, address string) {
		t.Helper()
		m, err := advisor.NewClaude(c, advisor.ClaudeConfig{Key: testKey, BaseURL: address + "/" + addressWords})
		if err != nil {
			t.Fatalf("NewClaude() error: %v", err)
		}
		_, err = m.Interpret(t.Context(), aProject)
		if r := reason(t, err); r != advisor.Unreachable {
			t.Errorf("the reason is %q, want %q", r, advisor.Unreachable)
		}
		if _, host, _ := strings.Cut(address, "://"); !strings.Contains(err.Error(), host) {
			t.Errorf("the error does not name the host that was tried, %s: %v", host, err)
		}
		leaksNothing(t, "the error", err.Error())
	}

	t.Run("an address that sends the request in circles", func(t *testing.T) {
		t.Parallel()
		around := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://"+r.Host+"/again?account="+addressWords, http.StatusTemporaryRedirect)
		}))
		t.Cleanup(around.Close)
		behindAGateway(t, around.URL)
	})

	t.Run("an address that does not speak the protocol it was asked in", func(t *testing.T) {
		t.Parallel()
		plain := httptest.NewServer(http.NotFoundHandler())
		t.Cleanup(plain.Close)
		behindAGateway(t, strings.Replace(plain.URL, "http://", "https://", 1))
	})

	t.Run("no answer in time", func(t *testing.T) {
		t.Parallel()
		a := serve(t, hanging)
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
		defer cancel()
		_, err := a.claude(t, c, nil).Interpret(ctx, aProject)
		if r := reason(t, err); r != advisor.TimedOut {
			t.Errorf("the reason is %q, want %q", r, advisor.TimedOut)
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want one that is context.DeadlineExceeded", err)
		}
	})

	t.Run("the person left", func(t *testing.T) {
		t.Parallel()
		a := serve(t, hanging)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err := a.claude(t, c, nil).Interpret(ctx, aProject)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want context.Canceled", err)
		}
		if f, ok := errors.AsType[*advisor.Failure](err); ok {
			t.Errorf("a request that was cancelled is reported as a failure of the model: %v", f)
		}
	})
}

// The service has one advisor for all its requests, so many ask it at once.
// The race detector reads along.
func TestClaudeIsAskedByManyAtOnce(t *testing.T) {
	t.Parallel()
	c := load(t)
	a := serve(t, saying(`{"title": "Van positions", "skills": [{"skill": "Golang", "level": "advanced", "reason": "The service is written in Go."}]}`, "end_turn"))
	m := a.claude(t, c, nil)
	want := []learning.Target{{Skill: id(t, c, "Golang"), Level: catalog.Advanced, Reason: "The service is written in Go."}}

	const callers = 12
	var all sync.WaitGroup
	for range callers {
		all.Go(func() {
			got, err := m.Interpret(t.Context(), aProject)
			if err != nil {
				t.Errorf("Interpret() error: %v", err)
				return
			}
			if !slices.Equal(got.Targets, want) {
				t.Errorf("Interpret() found %+v, want %+v", got.Targets, want)
			}
		})
	}
	all.Wait()
	if sent := a.requests(); len(sent) != callers {
		t.Errorf("the API was sent %d requests, want %d: one for each question", len(sent), callers)
	}
}

// Behind a Fallback, a model that fails is a note on an answer the rules
// wrote, and a line in the log that says why and repeats nothing.
func TestClaudeBehindAFallback(t *testing.T) {
	t.Parallel()
	c := load(t)

	tests := []struct {
		name    string
		answer  http.HandlerFunc
		timeout time.Duration
		notice  string
		lines   int // one for the failure, and one before it for an answer that arrived
		logged  []string
	}{
		{
			name: "the API is overloaded", answer: refusing(529, "overloaded_error"), timeout: time.Minute,
			notice: "The model's service is having trouble right now. This comes from the catalog's rules instead.",
			lines:  1,
			logged: []string{"level=WARN", "call=interpret", "reason=overloaded", "529", "req_test_1"},
		},
		{
			name: "the key is not accepted", answer: refusing(http.StatusUnauthorized, "authentication_error"), timeout: time.Minute,
			notice: "The model's service turned the request down; the server log says why. This comes from the catalog's rules instead.",
			lines:  1,
			logged: []string{"level=WARN", "call=interpret", "reason=rejected", "401", "authentication_error"},
		},
		{
			name: "the model takes too long", answer: hanging, timeout: 20 * time.Millisecond,
			notice: "The model did not answer within 20ms. This comes from the catalog's rules instead.",
			lines:  1,
			logged: []string{"level=WARN", "call=interpret", "reason=timeout"},
		},
		{
			name: "the model answers with prose", answer: saying("Sure: "+modelsWords, "end_turn"), timeout: time.Minute,
			notice: "The model's answer could not be used. This comes from the catalog's rules instead.",
			lines:  2,
			logged: []string{"level=INFO", "output_tokens=45", "level=WARN", "call=interpret", "reason=unusable"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := serve(t, tt.answer)
			var out bytes.Buffer
			log := slog.New(slog.NewTextHandler(&out, nil))
			f := advisor.NewFallback(a.claude(t, c, log), advisor.NewRules(c), tt.timeout, log)

			got, err := f.Interpret(t.Context(), aProject)
			if err != nil {
				t.Fatalf("Interpret() error: %v", err)
			}
			if want := (learning.Provenance{Source: learning.FromRules, Notice: tt.notice}); got.By != want {
				t.Errorf("the answer is signed %+v, want %+v", got.By, want)
			}
			var skills []catalog.SkillID
			for _, target := range got.Targets {
				skills = append(skills, target.Skill)
			}
			if want := []catalog.SkillID{id(t, c, "REST API"), id(t, c, "Golang"), id(t, c, "PostgreSQL")}; !slices.Equal(skills, want) {
				t.Errorf("the rules found %v, want REST API, Golang and PostgreSQL, %v", skills, want)
			}

			line := out.String()
			if strings.Count(line, "\n") != tt.lines {
				t.Errorf("the log has %d lines, want %d:\n%s", strings.Count(line, "\n"), tt.lines, line)
			}
			for _, part := range tt.logged {
				if !strings.Contains(line, part) {
					t.Errorf("the log does not say %q:\n%s", part, line)
				}
			}
			leaksNothing(t, "the log", line)
		})
	}
}

// A model that cannot be reached is the one failure whose cause is written
// by the network code and not by this package. The log names the address
// that was tried, and still repeats nothing of the request.
func TestClaudeBehindAFallbackWhenNobodyListens(t *testing.T) {
	t.Parallel()
	c := load(t)
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	var out bytes.Buffer
	log := slog.New(slog.NewTextHandler(&out, nil))
	m, err := advisor.NewClaude(c, advisor.ClaudeConfig{Key: testKey, Model: "claude-test-1", BaseURL: gone.URL, Log: log})
	if err != nil {
		t.Fatalf("NewClaude() error: %v", err)
	}
	f := advisor.NewFallback(m, advisor.NewRules(c), time.Minute, log)

	got, err := f.Interpret(t.Context(), aProject)
	if err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	want := learning.Provenance{Source: learning.FromRules, Notice: "The model could not be reached. This comes from the catalog's rules instead."}
	if got.By != want {
		t.Errorf("the answer is signed %+v, want %+v", got.By, want)
	}

	line := out.String()
	if strings.Count(line, "\n") != 1 {
		t.Errorf("the log has %d lines, want one:\n%s", strings.Count(line, "\n"), line)
	}
	for _, part := range []string{"level=WARN", "call=interpret", "reason=unreachable", strings.TrimPrefix(gone.URL, "http://")} {
		if !strings.Contains(line, part) {
			t.Errorf("the log does not say %q:\n%s", part, line)
		}
	}
	leaksNothing(t, "the log", line)
}

// garbled starts something that is no API: it reads a request and answers
// with the bytes it was given, whatever they are. It returns its address.
func garbled(t *testing.T, reply string) string {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return // the listener was closed: the test is over
			}
			go func() {
				defer func() { _ = conn.Close() }()
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
				// The request is read to its end first, so that the reply
				// is an answer to it and not a connection that was reset.
				in := bufio.NewReader(conn)
				length := 0
				for {
					line, err := in.ReadString('\n')
					if err != nil {
						return
					}
					if v, ok := strings.CutPrefix(strings.ToLower(line), "content-length:"); ok {
						length, _ = strconv.Atoi(strings.TrimSpace(v))
					}
					if line == "\r\n" {
						break
					}
				}
				if _, err := io.CopyN(io.Discard, in, int64(length)); err != nil {
					return
				}
				_, _ = io.WriteString(conn, reply)
			}()
		}
	}()
	return "http://" + ln.Addr().String()
}

// What the network code makes of an answer that is no answer quotes it, and
// whoever answers at the API's address chooses those words and how many
// there are. The error names the kind of trouble in words of its own,
// because the fallback writes it to the log.
func TestClaudeRepeatsNothingTheOtherEndSends(t *testing.T) {
	t.Parallel()
	c := load(t)
	flood := strings.Repeat("a", 100_000)

	for name, reply := range map[string]string{
		"a first line that is no status line":      "BANANA " + apisWords + " " + flood + "\r\n\r\n",
		"a header line without a colon":            "HTTP/1.1 200 OK\r\nno colon here " + apisWords + " " + flood + "\r\n\r\n",
		"a redirect to a place that is no address": "HTTP/1.1 307 Temporary Redirect\r\nLocation: http://%zz" + apisWords + flood + "\r\nContent-Length: 0\r\n\r\n",
		"a redirect to a host of many letters":     "HTTP/1.1 307 Temporary Redirect\r\nLocation: http://" + flood[:400] + ".invalid/\r\nContent-Length: 0\r\n\r\n",
		"a redirect to a host no host is called":   "HTTP/1.1 307 Temporary Redirect\r\nLocation: http://aaaa(aaaa).invalid/\r\nContent-Length: 0\r\n\r\n",
		"a content type in words of its own":       "HTTP/1.1 200 OK\r\nContent-Type: " + apisWords + "\r\nContent-Length: 2\r\n\r\n{}",
		"a body that breaks off":                   "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: 100\r\n\r\n{\"id\": \"" + apisWords,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			log := slog.New(slog.NewTextHandler(&out, nil))
			m, err := advisor.NewClaude(c, advisor.ClaudeConfig{Key: testKey, BaseURL: garbled(t, reply) + "/" + addressWords, Log: log})
			if err != nil {
				t.Fatalf("NewClaude() error: %v", err)
			}
			_, err = m.Interpret(t.Context(), aProject)
			if r := reason(t, err); r != advisor.Unreachable {
				t.Errorf("the reason is %q, want %q", r, advisor.Unreachable)
			}
			if text := err.Error(); len(text) > 200 || strings.Contains(text, "aaaa") {
				t.Errorf("the error is %d bytes long, and it should be a few words of this program's: %.300s", len(text), text)
			}
			leaksNothing(t, "the error", err.Error())

			// The same through the fallback, whose log line is what stays.
			f := advisor.NewFallback(m, advisor.NewRules(c), time.Minute, log)
			if _, err := f.Interpret(t.Context(), aProject); err != nil {
				t.Fatalf("Interpret() behind a fallback: %v", err)
			}
			for line := range strings.Lines(out.String()) {
				if len(line) > 400 || strings.Contains(line, "aaaa") {
					t.Errorf("a log line is %d bytes long, and it should be a few words of this program's: %.300s", len(line), line)
				}
			}
			leaksNothing(t, "the log", out.String())
		})
	}
}

// An answer that arrived was paid for, whether or not it can be used: the
// log says what each one cost and how it ended.
func TestClaudeLogsWhatAnAnswerCost(t *testing.T) {
	t.Parallel()
	c := load(t)
	golang := `{"title": "T", "skills": [{"skill": "Golang", "level": "advanced", "reason": "` + modelsWords + `"}]}`

	tests := []struct {
		name   string
		answer http.HandlerFunc
		used   bool
		stop   string
	}{
		{"an answer that is used", saying(golang, "end_turn"), true, "stop=end_turn"},
		{"an answer that ran into the token limit", saying(golang, "max_tokens"), false, "stop=max_tokens"},
		{"an answer in prose", saying("Sure: "+modelsWords, "end_turn"), false, "stop=end_turn"},
		{"an answer that stopped for a reason that is no name", saying(golang, modelsWords), false, "stop=unnamed"},
		{"an answer that gives no reason to stop", saying(golang, ""), false, "stop=unnamed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := serve(t, tt.answer)
			var out bytes.Buffer

			_, err := a.claude(t, c, slog.New(slog.NewTextHandler(&out, nil))).Interpret(t.Context(), aProject)
			if used := err == nil; used != tt.used {
				t.Fatalf("Interpret() error: %v, and the answer was to be used: %t", err, tt.used)
			}
			line := out.String()
			for _, part := range []string{"level=INFO", "call=interpret", "model=claude-test-1", "input_tokens=120", "output_tokens=45", tt.stop, "took="} {
				if !strings.Contains(line, part) {
					t.Errorf("the log does not say %q:\n%s", part, line)
				}
			}
			if strings.Count(line, "\n") != 1 {
				t.Errorf("the log has %d lines, want one:\n%s", strings.Count(line, "\n"), line)
			}
			leaksNothing(t, "the log", line)
		})
	}
}

// What the API calls an error, a request or a reason to stop goes into the
// error, and so into the log, when it is a name. Whatever answers at the
// API's address chooses these values: one that is no name stays out.
func TestClaudeRepeatsOnlyNamesFromTheWire(t *testing.T) {
	t.Parallel()
	c := load(t)
	endless := strings.Repeat("a", 3000)
	golang := `{"title": "T", "skills": [{"skill": "Golang", "level": "advanced", "reason": "r"}]}`
	turnedDown := func(kind, request string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Request-Id", request)
			w.WriteHeader(http.StatusBadRequest)
			body := map[string]any{"type": "error", "error": map[string]any{"type": kind, "message": "No."}}
			if err := json.MarshalWrite(w, body); err != nil {
				panic(err) // a mistake in the test itself
			}
		}
	}
	refusal := func(category string) http.HandlerFunc {
		return answering(http.StatusOK, map[string]any{
			"id": "msg_test", "type": "message", "role": "assistant", "model": "claude-test-1",
			"content":     []any{},
			"stop_reason": "refusal", "stop_sequence": nil,
			"stop_details": map[string]any{"type": "refusal", "category": category},
			"usage":        map[string]any{"input_tokens": 120, "output_tokens": 0},
		})
	}

	tests := []struct {
		name   string
		answer http.HandlerFunc
		want   advisor.Reason
		says   string
	}{
		{"an error type that is a sentence", turnedDown(theirWords, "req_test_1"), advisor.Rejected, "400 with no usable error type (request req_test_1)"},
		{"an error type without end", turnedDown(endless, "req_test_1"), advisor.Rejected, "400 with no usable error type (request req_test_1)"},
		{"an error type of plain words", turnedDown("please read this", "req_test_1"), advisor.Rejected, "400 with no usable error type (request req_test_1)"},
		{"an error with neither a type nor a request ID", turnedDown("", ""), advisor.Rejected, "400 with no usable error type (request unknown)"},
		{"a request ID that is a sentence", turnedDown("invalid_request_error", "req "+apisWords), advisor.Rejected, "400 invalid_request_error (request unknown)"},
		{"a request ID without end", turnedDown("invalid_request_error", endless), advisor.Rejected, "400 invalid_request_error (request unknown)"},
		{"a reason to stop that is a sentence", saying(golang, modelsWords), advisor.Unusable, "stopped early (no usable reason)"},
		{"a reason to stop without end", saying(golang, endless), advisor.Unusable, "stopped early (no usable reason)"},
		{"no reason to stop at all", saying(golang, ""), advisor.Unusable, "stopped early (no usable reason)"},
		{"a refusal of a category that is a sentence", refusal(modelsWords), advisor.Refused, "refusal (category unstated)"},
		{"a refusal of a category without end", refusal(endless), advisor.Refused, "refusal (category unstated)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := serve(t, tt.answer)
			var out bytes.Buffer

			_, err := a.claude(t, c, slog.New(slog.NewTextHandler(&out, nil))).Interpret(t.Context(), aProject)
			if r := reason(t, err); r != tt.want {
				t.Errorf("the reason is %q, want %q", r, tt.want)
			}
			if !strings.Contains(err.Error(), tt.says) {
				t.Errorf("the error does not say %q: %v", tt.says, err)
			}
			for what, text := range map[string]string{"the error": err.Error(), "the log": out.String()} {
				leaksNothing(t, what, text)
				if strings.Contains(text, "aaaaaaaa") {
					t.Errorf("%s repeats a value without end (%d bytes)", what, len(text))
				}
			}
		})
	}
}

// The client is told everything it knows by the service. What the SDK
// would pick up from the environment by itself stays out: here, headers to
// add to every request. Not parallel, because it changes the environment.
func TestClaudeTakesNothingFromTheEnvironment(t *testing.T) {
	t.Setenv("ANTHROPIC_CUSTOM_HEADERS", "X-From-The-Environment: yes")
	c := load(t)
	a := serve(t, saying(`{"title": "T", "skills": [{"skill": "Golang", "level": "advanced", "reason": "r"}]}`, "end_turn"))

	if _, err := a.claude(t, c, nil).Interpret(t.Context(), aProject); err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	if got := a.only(t).header.Get("X-From-The-Environment"); got != "" {
		t.Errorf("the request carries a header the environment named: %q", got)
	}
}
