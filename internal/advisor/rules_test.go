package advisor_test

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/williangf/skillpath/internal/advisor"
	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/learning"
	"github.com/williangf/skillpath/internal/planner"
)

func TestRulesInterpret(t *testing.T) {
	t.Parallel()
	c := load(t)
	rules := advisor.NewRules(c)

	tests := []struct {
		name    string
		project learning.Project
		want    []string // skill names, in the order the answer gives them
		notice  string   // what the rules say about their own answer
	}{
		{
			name:    "skills in the order they are named",
			project: learning.Project{Description: "A REST API written in Golang, with PostgreSQL behind it and shipped with Docker."},
			want:    []string{"REST API", "Golang", "PostgreSQL", "Docker"},
		},
		{
			name:    "the title counts",
			project: learning.Project{Title: "A Kotlin app", Description: "For Android phones."},
			want:    []string{"Kotlin", "Android"},
		},
		{
			name:    "a word inside another word is not a match",
			project: learning.Project{Description: "JavaScript on the front end, MySQL and NoSQL stores, reactive streams, github."},
			want:    []string{"JavaScript", "MySQL", "NoSQL"},
		},
		{
			name:    "the longest keyword wins",
			project: learning.Project{Description: "Reports from SQL Server, functions on AWS Lambda, pipelines in GitHub Actions."},
			want:    []string{"MSSQL", "AWS Lambda", "GitHub Actions"},
		},
		{
			name:    "names with punctuation",
			project: learning.Project{Description: "Node.js, Next.js. Later C# and C++, on ASP.NET Core; never plain .NET."},
			want:    []string{"Node.js", "Next.js", "C#", "C++", ".NET Core", ".NET"},
		},
		{
			name:    "ASP.NET without the Core is the older framework",
			project: learning.Project{Description: "asp.net mvc app, sql server, jquery"},
			want:    []string{".NET", "MSSQL", "jQuery"},
		},
		{
			name:    "a skill named twice is listed once, where it came first",
			project: learning.Project{Description: "Docker first. Then Redis. Then more Docker and docker again."},
			want:    []string{"Docker", "Redis"},
		},
		{
			name:    "Go by its short name, across a line break",
			project: learning.Project{Description: "A rate limiter written in\n  Go, with goroutines."},
			want:    []string{"Golang", "Go Concurrency"},
		},
		{
			name:    "the verb is not the language",
			project: learning.Project{Description: "Go and build something. Sign in. Go on."},
			want:    nil,
		},
		{
			name:    "Go by its short name, inside a sentence",
			project: learning.Project{Description: "We want to learn Go and ship a command-line tool."},
			want:    []string{"Golang"},
		},
		{
			name:    "Go at the start of a list",
			project: learning.Project{Description: "Go, PostgreSQL and Docker for a booking tool."},
			want:    []string{"Golang", "PostgreSQL", "Docker"},
		},
		{
			name:    "Go in front of another skill",
			project: learning.Project{Title: "Go REST API", Description: "- Go 1.27 or later\n- Kotlin-Go bridge"},
			want:    []string{"Golang", "REST API", "Kotlin"},
		},
		{
			name:    "Go with a version",
			project: learning.Project{Description: "Go 1.27 for the tooling."},
			want:    []string{"Golang"},
		},
		{
			name:    "a dash between two names joins them",
			project: learning.Project{Description: "A Kotlin-Go bridge."},
			want:    []string{"Kotlin", "Golang"},
		},
		{
			name:    "a dash in front of a line starts a sentence",
			project: learning.Project{Description: "Next steps:\n- Go through the backlog\n* Swift decisions"},
			want:    nil,
		},
		{
			name:    "a letter that shrinks in lower case moves nothing",
			project: learning.Project{Title: "İİİİİİ", Description: "Swift kotlin"},
			want:    []string{"Swift", "Kotlin"},
		},
		{
			name:    "the title ends where the description starts",
			project: learning.Project{Title: "Built in", Description: "Go on, then pay with a card."},
			want:    nil,
		},
		{
			name:    "a version number after a name",
			project: learning.Project{Description: "HTML5 and CSS3 pages, Python3 scripts and Vue3 on top."},
			want:    []string{"HTML", "CSS", "Python", "Vue.js"},
		},
		{
			name:    "names the way the catalog writes them",
			project: learning.Project{Description: "A Flask API with Bootstrap pages, built with Vite. Mobile clients in Swift and Dart."},
			want:    []string{"Flask", "API", "Bootstrap", "Vite", "Mobile", "Swift", "Dart"},
		},
		{
			name:    "an ordinary word is not a name",
			project: learning.Project{Description: "Express your ideas. Design a flask holder. Bootstrap it with a swift dart, and go live."},
			want:    nil,
		},
		{
			name:    "acronyms are names wherever they stand",
			project: learning.Project{Description: "QA for the JS client. RAG behind an AI helper."},
			want:    []string{"QA", "JavaScript", "RAG", "AI"},
		},
		{
			name:    "letters outside A to Z",
			project: learning.Project{Title: "KİTAP \u212a", Description: "İstanbul'da bir Kotlin uygulaması, PostgreSQL ile."},
			want:    []string{"Kotlin", "PostgreSQL"},
		},
		{
			name:    "nothing the catalog knows",
			project: learning.Project{Title: "Happier team", Description: "Make our retrospectives shorter."},
			want:    nil,
		},
		{
			name:    "nothing at all",
			project: learning.Project{},
			want:    nil,
		},
		{
			name:    "bytes that are no text move nothing",
			project: learning.Project{Title: "\xc3\x28\xa0\xa1", Description: "\xff\xff\xff kotlin and Go, docker\xff"},
			want:    []string{"Kotlin", "Golang", "Docker"},
		},

		// A name of several words is one skill, and not the skills its
		// words would name alone.
		{
			name:    "a name of several words, in any case",
			project: learning.Project{Description: "Logins use JSON Web Token auth and json web tokens. automation testing with Selenium."},
			want:    []string{"JWT", "Automation Testing", "Selenium"},
		},
		{
			name:    "a name that holds the keyword of another skill",
			project: learning.Project{Description: "Styling with Tailwind CSS. Calls the OpenAI API. A RESTful API. Files go to AWS S3."},
			want:    []string{"Tailwind", "OpenAI API", "REST API", "AWS S3"},
		},

		// Phrases that hold the name of a skill and do not mean it.
		{
			name:    "going live is not Go",
			project: learning.Project{Title: "Ready To Go Live Checklist", Description: "Launch plan with go-live in March, after go/no-go meetings."},
			want:    nil,
		},
		{
			name:    "going to market is not Go",
			project: learning.Project{Title: "Pay As You Go Billing", Description: "We start with go-to-market research. Go to market in May. Go for it."},
			want:    nil,
		},
		{
			name:    "logging in is not writing in Go",
			project: learning.Project{Description: "Once users log in go to the dashboard. When signed in go on.\nUsers sign in\nGo to the orders"},
			want:    nil,
		},
		{
			name:    "a line with nothing on it",
			project: learning.Project{Description: "Go\n\n   \nPostgres\n"},
			want:    []string{"Golang", "PostgreSQL"},
		},

		// Words that say too little to name a skill: a container is not
		// always Docker's, and tracing is not always of requests.
		{
			name: "words that say too little",
			project: learning.Project{Description: "Track shipping containers. Remote patient monitoring. Contact tracing and ray tracing. " +
				"Sales metrics. The wizard prompts for a PIN. A sales copilot. Serverless functions behind a message broker and a message queue."},
			want: nil,
		},
		{
			name:    "the same things by a name of their own",
			project: learning.Project{Description: "A Dockerfile for the containerized service, distributed tracing with OpenTelemetry, and Copilot for the tests."},
			want:    []string{"Docker", "Observability", "GitHub Copilot"},
		},
		{
			name:    "a keyword that ends in a number",
			project: learning.Project{Description: "Companion app for the Galaxy S30 camera. We bootstrap 50 of them a day."},
			want:    nil,
		},
		{
			name:    "a keyword of several words, written with hyphens",
			project: learning.Project{Description: "A react-native app with a spring-boot service, a machine-learning step and test-driven development."},
			want:    []string{"React Native", "Spring Boot", "Machine Learning", "Unit Testing"},
		},
		{
			name:    "a name written as two words",
			project: learning.Project{Description: "node js backend, next js frontend, a Nest JS API."},
			want:    []string{"Node.js", "Next.js", "Nest.js", "API"},
		},
		{
			name:    "what Go is used for names the language",
			project: learning.Project{Description: "A Go backend talking to Postgres, with a go service next to it."},
			want:    []string{"Golang", "PostgreSQL"},
		},
		{
			name:    "CI on its own",
			project: learning.Project{Description: "GitHub Actions for CI. The old repo needs a ci pipeline too."},
			want:    []string{"GitHub Actions", "CI/CD"},
		},
		{
			name:    "coroutines are Kotlin's",
			project: learning.Project{Description: "Android app in Kotlin using Jetpack Compose and coroutines for the offline sync."},
			want:    []string{"Android", "Kotlin", "Jetpack Compose", "Kotlin Coroutines"},
		},

		// A name that is also an ordinary word, where a capital says
		// nothing: at the start of a sentence, of a line, of a list item.
		{
			name:    "a name and another skill",
			project: learning.Project{Description: "Dart and Flutter app for field technicians. Swift or Kotlin later."},
			want:    []string{"Dart", "Flutter", "Swift", "Kotlin"},
		},
		{
			name:    "a verb and another verb",
			project: learning.Project{Description: "Design and build a shop. Go or stay."},
			want:    nil,
		},
		{
			name:    "a name that is the whole title",
			project: learning.Project{Title: "Go", Description: "I want to learn it for backend work."},
			want:    []string{"Golang"},
		},
		{
			name:    "a name that is the whole description",
			project: learning.Project{Title: "Next year", Description: "Swift."},
			want:    []string{"Swift"},
		},
		{
			name:    "a name that is the whole item of a list",
			project: learning.Project{Description: "Tech stack:\n- Go\n- PostgreSQL\n* Swift,\n• Node\n– Express;\n— Flask"},
			want:    []string{"Golang", "PostgreSQL", "Swift", "Node.js", "Express.js", "Flask"},
		},
		{
			name:    "a name that is the whole line",
			project: learning.Project{Description: "Stack\nGo\nPostgres\n  Dart  \nRedis"},
			want:    []string{"Golang", "PostgreSQL", "Dart", "Redis"},
		},
		{
			name:    "a line starts a sentence without a full stop",
			project: learning.Project{Description: "Goals for the quarter\nGo through the backlog\nExpress checkout for returning customers\nMobile first design\n\"Swift\" decisions\nBuilt with Laravel"},
			want:    []string{"Laravel"},
		},
		{
			name:    "an abbreviation does not end a sentence",
			project: learning.Project{Description: "A compiled language, e.g. Go or i.e. Swift. We weighed Rust vs. Dart."},
			want:    []string{"Golang", "Swift", "Rust", "Dart"},
		},
		{
			name:    "every abbreviation, before a name that says nothing about what follows",
			project: learning.Project{Description: "Something quick, e.g. Flask on one box. A phone app, i.e. Swift on one side. Speed vs. Go on the other."},
			want:    []string{"Flask", "Swift", "Golang"},
		},
		{
			name:    "a word that ends like an abbreviation does",
			project: learning.Project{Description: "We thank the devs. Go on from there, etc. Swift decisions."},
			want:    nil,
		},
		{
			name:    "a list of names goes on with a name",
			project: learning.Project{Description: "Go, Gin and GORM for a queue. Swift/Combine screens. Dart & Flame. Node + Fastify."},
			want:    []string{"Golang", "Swift", "Dart", "Node.js"},
		},
		{
			name:    "a list that goes on with a skill in small letters",
			project: learning.Project{Description: "Go, postgres and docker."},
			want:    []string{"Golang", "PostgreSQL", "Docker"},
		},
		{
			name:    "a phrase that names nothing is no skill to follow",
			project: learning.Project{Description: "Swift go-live checks. Express ray tracing."},
			want:    nil,
		},
		{
			name:    "a list of other words",
			project: learning.Project{Description: "Swift, secure payments. Mobile, tablet and desktop layouts. Design/build cycle. Express + cheap delivery."},
			want:    nil,
		},
		{
			name:    "the words that follow a technology",
			project: learning.Project{Description: "Go is the main language. Swift for the phones. Express backend. Node services. Flask handles the admin pages."},
			want:    []string{"Golang", "Swift", "Express.js", "Node.js", "Flask"},
		},
		{
			name:    "the words that follow a verb or an adjective",
			project: learning.Project{Description: "Go through the list. Swift decisions. Express checkout for the store. Mobile first. Design systems that last."},
			want:    nil,
		},
		{
			name:    "a word joined to a name",
			project: learning.Project{Description: "Go-based workers. Flask-powered pages. Swift-footed couriers. Express-lane checkout."},
			want:    []string{"Golang", "Flask"},
		},
		{
			name:    "a colon in front of what the name is used with",
			project: learning.Project{Description: "Go: REST API from scratch. Design: a new logo."},
			want:    []string{"Golang", "REST API"},
		},
		{
			name:    "a version in brackets",
			project: learning.Project{Description: "Go (1.22+) service with a Postgres queue. Express (overnight) parcels."},
			want:    []string{"Golang", "PostgreSQL"},
		},
		{
			name:    "a number that is no version",
			project: learning.Project{Description: "Swift 2-day delivery. Express 24h courier. Node 20 on the servers."},
			want:    []string{"Node.js"},
		},
		{
			name:    "a numbered list",
			project: learning.Project{Description: "Stack:\n1. PostgreSQL\n2. Redis\n3. Go\n4) Flask\n5. Express checkout"},
			want:    []string{"PostgreSQL", "Redis", "Golang", "Flask"},
		},
		{
			name:    "items on one line",
			project: learning.Project{Description: "Stack: Python – Flask – Postgres\nLanguage - Go"},
			want:    []string{"Python", "Flask", "PostgreSQL", "Golang"},
		},
		{
			name:    "an item that is more than a name",
			project: learning.Project{Description: "Steps: walk through it – Swift moves – go home"},
			want:    nil,
		},
		{
			name:    "an item whose mark has no space behind it",
			project: learning.Project{Description: "stack:\n-go\n-postgres"},
			want:    []string{"Golang", "PostgreSQL"},
		},
		{
			name:    "the first item of a line is one when a skill follows it",
			project: learning.Project{Description: "Express - parcels in a day\nGo - Postgres - Redis\nSwift | Kotlin"},
			want:    []string{"Golang", "PostgreSQL", "Redis", "Swift", "Kotlin"},
		},

		// The same names in small letters or in capitals, where no letter
		// says whether a word is a name.
		{
			name:    "small letters behind a word that introduces a technology",
			project: learning.Project{Description: "a cli in go that tails logs, with an admin page written in flask. we want to learn swift, using dart for the app."},
			want:    []string{"Golang", "Flask", "Swift", "Dart"},
		},
		{
			name:    "small letters in front of what the word is about",
			project: learning.Project{Description: "pay with express delivery, in swift succession. throw in dart boards and a flask holder. sit in go 2 minutes."},
			want:    nil,
		},
		{
			name:    "small letters in a list of skills",
			project: learning.Project{Description: "need someone who knows node, express and mongo. also postgres, redis, and go. maybe kotlin/swift."},
			want:    []string{"Node.js", "Express.js", "MongoDB", "PostgreSQL", "Redis", "Golang", "Kotlin", "Swift"},
		},
		{
			name:    "a name that waits for the one after it",
			project: learning.Project{Description: "we know express, node and mongo."},
			want:    []string{"Express.js", "Node.js", "MongoDB"},
		},
		{
			name:    "every way to join two items of a list",
			project: learning.Project{Description: "docker, go. redis + dart. python & flask. kotlin or swift?"},
			want:    []string{"Docker", "Golang", "Redis", "Dart", "Python", "Flask", "Kotlin", "Swift"},
		},
		{
			name:    "a phrase that names nothing is no skill to stand behind",
			project: learning.Project{Description: "after the go-live, express. on the go and swift."},
			want:    nil,
		},
		{
			name:    "capitals in a list of skills",
			project: learning.Project{Title: "GO + POSTGRES + REDIS RATE LIMITER", Description: "FLASK API WITH JWT AUTH"},
			want:    []string{"Golang", "PostgreSQL", "Redis", "Flask", "API", "JWT"},
		},
		{
			name:    "a list that closes with a verb",
			project: learning.Project{Description: "Learn python and go deeper. Install redis and go through the tutorial. Set up docker and express yourself."},
			want:    []string{"Python", "Redis", "Docker"},
		},
		{
			name:    "a list of other words in small letters",
			project: learning.Project{Description: "swift, secure payments. swift, Secure payments. mobile, tablet and desktop. come and go, design or build."},
			want:    nil,
		},
		{
			name:    "small letters alone on a line",
			project: learning.Project{Description: "stack:\n- postgres\n- go\nflask\n3. dart\nkotlin | swift"},
			want:    []string{"PostgreSQL", "Golang", "Flask", "Dart", "Kotlin", "Swift"},
		},
		{
			name:    "small letters with nothing to go by",
			project: learning.Project{Description: "we go when the express lane is open and the design is swift, mobile first, with a dart and a flask. They go (2 at a time) and we go 3 times."},
			want:    nil,
		},
		{
			name:    "the next line is not what a name goes on with",
			project: learning.Project{Description: "Ship it. Go\n4 things are left. Go\nPostgres can wait."},
			want:    []string{"PostgreSQL"},
		},
		{
			name:    "a hyphen joins a word to another",
			project: learning.Project{Description: "Start with go-to recipes. Kids learn go-karting. A non-express api. Pages in flask-based style."},
			want:    []string{"API", "Flask"},
		},
		{
			name:    "an acronym in small letters is another word",
			project: learning.Project{Description: "the rest is easy, with ai and a rag."},
			want:    nil,
		},
		{
			name:    "an acronym that is no other word, in small letters",
			project: learning.Project{Description: "the tests are in ts, the widget in js, and qa signs it off."},
			want:    []string{"TypeScript", "JavaScript", "QA"},
		},
		{
			name:    "a question and an exclamation end a sentence",
			project: learning.Project{Description: "What now? Go on! Swift decisions follow."},
			want:    nil,
		},
		{
			name:    "list marks in the middle of a line",
			project: learning.Project{Description: "Steps: • Go through it – Swift moves — Express lanes * Mobile first - Design reviews"},
			want:    nil,
		},
		{
			name:    "a quote or a bracket in front of a sentence",
			project: learning.Project{Title: "\"Swift\" exit", Description: "\"Go on\" is the motto. (Express lanes.) [Mobile first.] 'Design reviews.' “Dart throws.”"},
			want:    nil,
		},
		{
			name:    "a name the text ends with, after a full stop",
			project: learning.Project{Title: "Sign in", Description: "It works. Go"},
			want:    nil,
		},
		{
			name:    "a digit in front of a keyword is part of a word",
			project: learning.Project{Description: "A 3docker fork with 2redis inside."},
			want:    nil,
		},
		{
			name:    "a line that breaks off behind the word that introduces a name",
			project: learning.Project{Description: "The importer stays in Kotlin and the workers are rewritten in\nGo since one binary is easier to ship."},
			want:    []string{"Kotlin", "Golang"},
		},
		{
			name:    "two names on a line each are not the one their words spell",
			project: learning.Project{Description: "Stack:\nAzure\nDevOps\nDocker"},
			want:    []string{"Azure", "DevOps", "Docker"},
		},
		{
			name:    "a name of two words that a line break runs through",
			project: learning.Project{Description: "The builds run on Azure\nDevOps and ship with Docker."},
			want:    []string{"Azure DevOps", "Docker"},
		},
		{
			name:    "the capital that starts the next line says nothing",
			project: learning.Project{Description: "Swift,\nSecure payments.\nExpress,\nNext-day and economy shipping."},
			want:    nil,
		},
		{
			name:    "a list that goes on in the next line",
			project: learning.Project{Description: "Swift,\nKotlin and a shared API."},
			want:    []string{"Swift", "Kotlin", "API"},
		},
		{
			name:    "a mark of more than one byte in front of the word that introduces a name",
			project: learning.Project{Description: "the backend—in go—is small. ¿learn swift? …using dart."},
			want:    []string{"Golang", "Swift", "Dart"},
		},
		{
			name:    "a text that puts no space between its words",
			project: learning.Project{Title: "Kotlinで書かれたAndroidアプリ", Description: "用Go写的服务，使用Python和Docker"},
			want:    []string{"Kotlin", "Android", "Golang", "Python", "Docker"},
		},
		{
			name:    "a name and the skill it is used for",
			project: learning.Project{Description: "A Go API for bookings."},
			want:    []string{"Golang", "API"},
		},
		{
			name:    "a name and the skill it is used for, in small letters",
			project: learning.Project{Description: "a go api for bookings"},
			want:    []string{"Golang", "API"},
		},
		{
			name:    "one of them and several",
			project: learning.Project{Description: "Dockerfiles for each service, JWTs for auth, one endpoint per resource and a unit test per handler."},
			want:    []string{"Docker", "JWT", "REST API", "Unit Testing"},
		},
		{
			name:    "a skill named by what it is not",
			project: learning.Project{Description: "A non-relational database such as MongoDB, since No-SQL fits the data."},
			want:    []string{"NoSQL", "MongoDB"},
		},
		{
			name:    "what something written in a language is for",
			project: learning.Project{Description: "a tool in go to tail logs"},
			want:    []string{"Golang"},
		},
		{
			name:    "a name behind a verb that takes a technology",
			project: learning.Project{Description: "we use go for the backend. I know swift and want to learn kotlin."},
			want:    []string{"Golang", "Swift", "Kotlin"},
		},
		{
			name:    "two names set against each other",
			project: learning.Project{Description: "rust vs go\nswift vs. kotlin\ndocker versus flask"},
			want:    []string{"Rust", "Golang", "Swift", "Kotlin", "Docker", "Flask"},
		},
		{
			name:    "a version behind a name in small letters",
			project: learning.Project{Description: "a service written in go 1.22"},
			want:    []string{"Golang"},
		},
		{
			name:    "a number behind a name in small letters that is no version",
			project: learning.Project{Description: "we are back in go 2 minutes later, in swift 3."},
			want:    nil,
		},
		{
			name:    "a name that owns something",
			project: learning.Project{Description: "Go's standard library is enough here. Swift’s concurrency model for the phone."},
			want:    []string{"Golang", "Swift"},
		},
		{
			name:    "what a technology has, can and makes",
			project: learning.Project{Description: "Go has what this needs. Flask workers drain the queue. Express command-line tool for the team."},
			want:    []string{"Golang", "Flask", "Express.js"},
		},
		{
			name: "no more than a project can be about",
			project: learning.Project{Description: "python java kotlin golang php ruby rust elixir scala clojure " +
				"docker kubernetes terraform redis"},
			want:   []string{"Python", "Java", "Kotlin", "Golang", "PHP", "Ruby", "Rust", "Elixir"},
			notice: "The description mentions 14 skills, and the first 8 were taken.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := rules.Interpret(t.Context(), tt.project)
			if err != nil {
				t.Fatalf("Interpret() error: %v", err)
			}
			var names []string
			for _, target := range got.Targets {
				names = append(names, c.Name(target.Skill))
				if target.Level != catalog.Intermediate {
					t.Errorf("%s is asked for at %s, want intermediate", c.Name(target.Skill), target.Level)
				}
				if !strings.HasPrefix(target.Reason, "The description mentions ") && !strings.HasPrefix(target.Reason, "The title mentions ") {
					t.Errorf("%s has the reason %q, want the word that was found", c.Name(target.Skill), target.Reason)
				}
			}
			if !slices.Equal(names, tt.want) {
				t.Errorf("Interpret() found %q, want %q", names, tt.want)
			}
			if want := (learning.Provenance{Source: learning.FromRules, Notice: tt.notice}); got.By != want {
				t.Errorf("Interpret() is signed %+v, want %+v", got.By, want)
			}
		})
	}
}

// The rules line their keywords up with the text byte by byte, which holds
// as long as a keyword has no letter that changes its length with its case.
// The reason for a skill quotes the description the way it was written, not
// the keyword that found it there.
func TestRulesQuoteThePerson(t *testing.T) {
	t.Parallel()
	got, err := advisor.NewRules(load(t)).Interpret(t.Context(), learning.Project{
		Title:       "Bookings in  kotlin",
		Description: "\xff\xff\xff A REST  API in Go,\nwith PostgreSQL and docker. The admin pages use Flask and JSON Web  Token.",
	})
	if err != nil {
		t.Fatalf("Interpret() error: %v", err)
	}
	var reasons []string
	for _, target := range got.Targets {
		reasons = append(reasons, target.Reason)
	}
	want := []string{
		`The title mentions "kotlin".`,
		`The description mentions "REST API".`,
		`The description mentions "Go".`,
		`The description mentions "PostgreSQL".`,
		`The description mentions "docker".`,
		`The description mentions "Flask".`,
		`The description mentions "JSON Web Token".`,
	}
	if !slices.Equal(reasons, want) {
		t.Errorf("Interpret() gives the reasons\n got: %q\nwant: %q", reasons, want)
	}
}

// A name that is also an ordinary word counts at the start of a sentence
// when one of a few words follows it. Each of them is tried with a name
// that nothing else in the sentence gives away.
func TestRulesKnowTheWordsThatFollowATechnology(t *testing.T) {
	t.Parallel()
	c := load(t)
	rules := advisor.NewRules(c)
	found := func(name, description string) bool {
		got, err := rules.Interpret(t.Context(), learning.Project{Description: description})
		if err != nil {
			t.Fatalf("Interpret() error: %v", err)
		}
		return len(got.Targets) == 1 && got.Targets[0].Skill == id(t, c, name)
	}

	follow := []string{
		"is", "was", "as", "for",
		"app", "apps", "backend", "binary", "bot", "bots", "cli", "client", "clients", "code", "command", "crud",
		"database", "databases", "developer", "developers", "frontend", "function", "functions", "library",
		"middleware", "module", "modules", "package", "plugin", "project", "rewrite", "script", "scripts", "sdk",
		"server", "servers", "service", "services", "tool", "tools", "web", "worker", "workers",
		"can", "compiles", "handles", "has", "lets", "makes", "powers", "runs", "serves", "will",
	}
	same(t, "the words that follow a technology", advisor.AfterName, follow)
	for _, word := range follow {
		// "flask app" is a keyword of Flask, which finds it whatever this
		// list holds. Those words are tried behind a name with no such
		// keyword.
		name := "Flask"
		if word == "app" || word == "apps" {
			name = "Dart"
		}
		// Written with a capital too, as in a headline.
		for _, w := range []string{word, strings.ToUpper(word[:1]) + word[1:]} {
			if description := name + " " + w + " everything else."; !found(name, description) {
				t.Errorf("%q does not name %s", description, name)
			}
		}
	}
	for _, word := range []string{"holder", "of", "and", "it", "isn", "apply", "served"} {
		if description := "Flask " + word + " everything else."; found("Flask", description) {
			t.Errorf("%q names Flask", description)
		}
	}
}

// same fails a test unless a list the rules read by holds the entries the
// test tries: all of them, so that none is in the list for nothing, and no
// other, so that none is in the list untried.
func same(t *testing.T, what string, list, tried []string) {
	t.Helper()
	if has, tries := slices.Sorted(slices.Values(list)), slices.Sorted(slices.Values(tried)); !slices.Equal(has, tries) {
		t.Errorf("the rules know %s as\n%q\nand the test tries\n%q", what, has, tries)
	}
}

// In small letters a name that is also an ordinary word counts behind a
// word that introduces a technology, as long as no word follows that makes
// it an adjective or a verb. Every word of both kinds is tried, and so are
// the words a hyphen joins on and the marks that part the items of a line.
func TestRulesKnowWhatStandsAroundATechnology(t *testing.T) {
	t.Parallel()
	c := load(t)
	rules := advisor.NewRules(c)
	flask := id(t, c, "Flask")
	names := func(description string) bool {
		got, err := rules.Interpret(t.Context(), learning.Project{Description: description})
		if err != nil {
			t.Fatalf("Interpret() error: %v", err)
		}
		return slices.ContainsFunc(got.Targets, func(target learning.Target) bool { return target.Skill == flask })
	}
	want := func(t *testing.T, description string, found bool) {
		t.Helper()
		if names(description) != found {
			t.Errorf("%q names Flask: %t, want %t", description, !found, found)
		}
	}

	t.Run("the words that introduce one", func(t *testing.T) {
		t.Parallel()
		introduce := []string{"in", "with", "using", "use", "uses", "learn", "learning", "know", "knows"}
		same(t, "the words that introduce a technology", advisor.Introduces, introduce)
		for _, word := range introduce {
			want(t, "pages "+word+" flask.", true)
			want(t, "PAGES "+strings.ToUpper(word)+" FLASK", true)
			want(t, "pages "+word+"-flask.", false) // joined to it, not in front of it
		}
		for _, word := range []string{"near", "of", "a", "within", "learned"} {
			want(t, "pages "+word+" flask.", false)
		}
	})

	t.Run("the words that can follow any noun", func(t *testing.T) {
		t.Parallel()
		carry := []string{"and", "or", "to", "with", "that", "which", "so", "because", "but", "instead"}
		same(t, "the words that can follow any noun", advisor.CarriesOn, carry)
		for _, word := range carry {
			want(t, "pages in flask "+word+" more of them", true)
		}
		// What follows a technology follows it here as well: a word from
		// that list which is in no other.
		want(t, "pages in flask middleware", true)
		for _, word := range []string{"holder", "delivery", "ahead", "home", "too"} {
			want(t, "pages in flask "+word+" more of them", false)
		}
		// The line ends what is said, whatever the next one starts with,
		// and so does a mark or a dash that stands apart.
		want(t, "pages in flask\nholders are extra", true)
		want(t, "pages in flask - holders are extra", true)
		want(t, "pages in flask (holders are extra)", true)
		want(t, "pages in flask-holders", false)
	})

	t.Run("the words between two items of a list", func(t *testing.T) {
		t.Parallel()
		between := []string{"and", "or", "vs", "versus"}
		same(t, "the words between two items of a list", advisor.Joins, between)
		for _, word := range between {
			want(t, "pages on docker "+word+" flask", true)      // behind a skill
			want(t, "some flask "+word+" docker pages", true)    // in front of one
			want(t, "pages on docks "+word+" flask", false)      // behind no skill
			want(t, "some flask "+word+" dockside pages", false) // in front of none
		}
		want(t, "pages on docker vs. flask", true)
		want(t, "some flask vs. docker pages", true)
		want(t, "pages on docker and. flask", false)
		want(t, "pages on docker than flask", false)
	})

	t.Run("the words a hyphen joins on", func(t *testing.T) {
		t.Parallel()
		joined := []string{"based", "powered"}
		same(t, "the words a hyphen joins on", advisor.JoinedOn, joined)
		for _, word := range joined {
			want(t, "Flask-"+word+" pages.", true)
			want(t, "some flask-"+word+" pages.", true)
		}
		want(t, "Flask-shaped pages.", false)
		want(t, "some flask-shaped pages.", false)
	})

	t.Run("the marks between the items of a line", func(t *testing.T) {
		t.Parallel()
		marks := []string{" - ", " – ", " — ", " • ", " * ", " | "}
		same(t, "the marks between the items of a line", advisor.ItemMarks, marks)
		for _, mark := range marks {
			want(t, "Tools:"+mark+"Flask"+mark+"hammers", true)
			want(t, "tools:"+mark+"flask"+mark+"hammers", true)
			want(t, "tools:"+mark+"flask holders"+mark+"hammers", false)
		}
		want(t, "tools: one ~ flask ~ hammers", false)
	})
}

// A phrase that holds the name of a skill and names none is in its list
// for a sentence that would name the skill without it. Each phrase has its
// sentence here, so that none stays in the list for nothing.
func TestRulesKnowThePhrasesThatNameNothing(t *testing.T) {
	t.Parallel()
	rules := advisor.NewRules(load(t))
	found := func(t *testing.T, description string) []learning.Target {
		t.Helper()
		got, err := rules.Interpret(t.Context(), learning.Project{Description: description})
		if err != nil {
			t.Fatalf("Interpret() error: %v", err)
		}
		return got.Targets
	}

	sentences := map[string]string{
		"go live":       "The Go Live checklist for March.",
		"go-live":       "A Go-Live plan for March.",
		"go/no-go":      "The Go/No-Go meeting on Friday.",
		"no-go":         "Mark the No-Go zones on a map.",
		"go to market":  "Our Go To Market plan.",
		"go-to-market":  "A Go-To-Market plan.",
		"go for it":     "The Go For It campaign.",
		"good to go":    "A Good To Go checklist.",
		"ready to go":   "A Ready To Go kit for new shops.",
		"on the go":     "Banking On The Go.",
		"pay as you go": "Pay As You Go billing.",
		"pay-as-you-go": "Pay-As-You-Go billing.",
		"to-go":         "A To-Go Service counter.",
		"log in go":     "Users log in go for the daily summary.",
		"logged in go":  "Once logged in go for the daily summary.",
		"sign in go":    "Users sign in go for the daily summary.",
		"signed in go":  "When signed in go for the daily summary.",
		"check in go":   "Guests check in go for breakfast.",
		"checked in go": "Once checked in go for breakfast.",
		"grab and go":   "A Grab And Go counter.",
		"grab & go":     "A Grab & Go counter.",
		"scan and go":   "The Scan And Go checkout.",
		"scan & go":     "The Scan & Go checkout.",
		"stop and go":   "A Stop And Go traffic game.",
		"touch and go":  "It was Touch And Go for a while.",
		"pokemon go":    "A Pokemon Go companion.",
		"pokémon go":    "A Pokémon Go companion.",
		"guard rails":   "Add guard rails so the bot never quotes prices.",
	}
	same(t, "the phrases that name nothing", advisor.NotSkills, slices.Collect(maps.Keys(sentences)))
	for phrase, sentence := range sentences {
		if !strings.Contains(strings.ToLower(sentence), phrase) {
			t.Errorf("the sentence %q does not hold the phrase %q", sentence, phrase)
		}
		if got := found(t, sentence); len(got) != 0 {
			t.Errorf("%q names %d skills (%s), want none", sentence, len(got), got[0].Reason)
		}
	}

	// In small letters these name nothing. With the capital the same words
	// say what something is written in.
	small := map[string]string{
		"in go to the":   "Once everything is in go to the summary.",
		"in go to a":     "Once everything is in go to a summary page.",
		"with go to the": "Orders it cannot deal with go to the manual queue.",
		"with go to a":   "Orders it cannot deal with go to a manual queue.",
	}
	same(t, "the phrases that name nothing in small letters", advisor.NotSkillsInSmallLetters, slices.Collect(maps.Keys(small)))
	for phrase, sentence := range small {
		if !strings.Contains(sentence, phrase) {
			t.Errorf("the sentence %q does not hold the phrase %q", sentence, phrase)
		}
		if got := found(t, sentence); len(got) != 0 {
			t.Errorf("%q names %d skills (%s), want none", sentence, len(got), got[0].Reason)
		}
		capital := strings.Replace(sentence, " go ", " Go ", 1)
		if got := found(t, capital); len(got) != 1 || got[0].Reason != `The description mentions "Go".` {
			t.Errorf("%q names %+v, want Go the language", capital, got)
		}
	}
}

func TestNewRules(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Error("NewRules() without a catalog did not panic")
		}
	}()
	advisor.NewRules(nil)
}

// Every keyword, every name and every other name of a skill finds that
// skill in a sentence, whatever else the catalog holds.
func TestRulesFindEverySkillByEveryNameItHas(t *testing.T) {
	t.Parallel()
	c := load(t)
	rules := advisor.NewRules(c)
	var words int
	for s := range c.Skills() {
		for _, word := range slices.Concat([]string{s.Name}, s.Aliases, s.Keywords) {
			words++
			got, err := rules.Interpret(t.Context(), learning.Project{Description: "We have " + word + " here."})
			if err != nil {
				t.Fatalf("Interpret() error: %v", err)
			}
			if !slices.ContainsFunc(got.Targets, func(target learning.Target) bool { return target.Skill == s.ID }) {
				t.Errorf("%q does not find %s", word, s.Name)
			}
		}
	}
	if words < 300 {
		t.Errorf("only %d names and keywords were tried: the catalog has more", words)
	}
}

func TestKeywordsStayInPlainLetters(t *testing.T) {
	t.Parallel()
	for s := range load(t).Skills() {
		for _, k := range s.Keywords {
			if strings.ContainsFunc(k, func(r rune) bool { return r > unicode.MaxASCII }) {
				t.Errorf("keyword %q of %s has a letter outside ASCII", k, s.Name)
			}
		}
	}
}

// However many names wait on one another, the answer comes at once: each of
// them is asked a few times, and not once for every other name. Read the
// slow way, the description below keeps a processor busy for minutes.
func TestRulesInterpretAtOnce(t *testing.T) {
	t.Parallel()
	c := load(t)
	rules := advisor.NewRules(c)
	// Every "go" waits for the one behind it, and only the last of them
	// stands in front of a skill.
	project := learning.Project{Description: strings.Repeat("go,", 5000) + "docker"}

	type answer struct {
		reading learning.Interpretation
		err     error
	}
	ctx, done := t.Context(), make(chan answer, 1)
	go func() {
		reading, err := rules.Interpret(ctx, project)
		done <- answer{reading: reading, err: err}
	}()
	select {
	case got := <-done:
		if got.err != nil {
			t.Fatalf("Interpret() error: %v", got.err)
		}
		var names []string
		for _, target := range got.reading.Targets {
			names = append(names, c.Name(target.Skill))
		}
		if want := []string{"Golang", "Docker"}; !slices.Equal(names, want) {
			t.Errorf("Interpret() found %q, want %q", names, want)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Interpret() has not answered after 10 seconds")
	}
}

// The rules answer at once, and still not a request that is over.
func TestRulesDoNotAnswerARequestThatIsOver(t *testing.T) {
	t.Parallel()
	c := load(t)
	rules := advisor.NewRules(c)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := rules.Interpret(ctx, learning.Project{Description: "A REST API in Golang."}); !errors.Is(err, context.Canceled) {
		t.Errorf("Interpret() error = %v, want context.Canceled", err)
	}
	step := planner.Step{Skill: id(t, c, "Golang"), To: catalog.Intermediate}
	if _, err := rules.Brief(ctx, learning.BriefRequest{Step: step}); !errors.Is(err, context.Canceled) {
		t.Errorf("Brief() error = %v, want context.Canceled", err)
	}
}

// Advice is about a skill of the catalog. For any other there is none,
// which is an error and not advice on a skill without a name.
func TestRulesBriefASkillTheCatalogLacks(t *testing.T) {
	t.Parallel()
	c := load(t)
	rules := advisor.NewRules(c)
	unknown := catalog.SkillID(0)
	for s := range c.Skills() {
		unknown = max(unknown, s.ID+1)
	}

	got, err := rules.Brief(t.Context(), learning.BriefRequest{Step: planner.Step{Skill: unknown, To: catalog.Intermediate}})
	if err == nil || !strings.Contains(err.Error(), "the catalog does not have") {
		t.Errorf("Brief() = %+v, %v; want an error that says the catalog does not have the skill", got, err)
	}
}

func TestRulesBrief(t *testing.T) {
	t.Parallel()
	c := load(t)
	rules := advisor.NewRules(c)
	golang, js, services := id(t, c, "Golang"), id(t, c, "JavaScript"), id(t, c, "Go HTTP Services")

	step := planner.Step{
		Skill:    golang,
		From:     catalog.Beginner,
		To:       catalog.Intermediate,
		Origin:   planner.Prerequisite,
		NeededBy: []catalog.SkillID{services},
		Effort:   40 * time.Hour,
		Credits: []planner.Credit{
			{From: js, Level: catalog.Expert, Share: 0.2, Note: "Control flow carries over. The idioms are new."},
		},
	}
	got, err := rules.Brief(t.Context(), learning.BriefRequest{Goal: "Go backend developer", Step: step})
	if err != nil {
		t.Fatalf("Brief() error: %v", err)
	}

	for _, want := range []string{
		"Golang",                        // the skill by name
		"You are at beginner already",   // where the person starts
		"You know JavaScript",           // what they bring along
		"The idioms are new.",           // and what does not carry over
		"Go HTTP Services builds on it", // why the step is on the path
	} {
		if !strings.Contains(got.Focus, want) {
			t.Errorf("Brief() focus = %q, want it to contain %q", got.Focus, want)
		}
	}
	if len(got.Practice) != 3 {
		t.Errorf("Brief() suggests %d things to do, want 3: %q", len(got.Practice), got.Practice)
	}
	for _, line := range slices.Concat(got.Practice, got.DoneWhen[1:]) {
		if !strings.Contains(line, "Golang") || strings.Contains(line, "{skill}") {
			t.Errorf("Brief() line %q, want the skill's name in it", line)
		}
	}
	if got.DoneWhen[0] != catalog.Intermediate.Milestone() {
		t.Errorf("Brief() first check = %q, want the milestone of the level", got.DoneWhen[0])
	}
	if got.Skill != golang || got.From != catalog.Beginner || got.To != catalog.Intermediate {
		t.Errorf("Brief() is about %s from %s to %s, want the step it was asked about", c.Name(got.Skill), got.From, got.To)
	}
	if want := (learning.Provenance{Source: learning.FromRules}); got.By != want {
		t.Errorf("Brief() is signed %+v, want %+v", got.By, want)
	}

	t.Run("the same question gets the same answer", func(t *testing.T) {
		t.Parallel()
		again, err := rules.Brief(t.Context(), learning.BriefRequest{Goal: "Go backend developer", Step: step})
		if err != nil {
			t.Fatalf("Brief() error: %v", err)
		}
		if !reflect.DeepEqual(again, got) {
			t.Errorf("Brief() gave two answers:\n%+v\n%+v", got, again)
		}
	})

	// Another skill may build on what the goal asks for. That is not why
	// it is on the path.
	t.Run("a step that is there for its own sake", func(t *testing.T) {
		t.Parallel()
		for _, origin := range []planner.Origin{planner.FromGoal, planner.FromPerson} {
			own := step
			own.Origin = origin
			got, err := rules.Brief(t.Context(), learning.BriefRequest{Step: own})
			if err != nil {
				t.Fatalf("Brief() error: %v", err)
			}
			if strings.Contains(got.Focus, "builds on it") {
				t.Errorf("Brief() for a step of origin %q says %q, want no word about what builds on it", origin, got.Focus)
			}
		}
	})

	t.Run("a prerequisite nothing is known to need", func(t *testing.T) {
		t.Parallel()
		alone := step
		alone.NeededBy = nil
		got, err := rules.Brief(t.Context(), learning.BriefRequest{Step: alone})
		if err != nil {
			t.Fatalf("Brief() error: %v", err)
		}
		if strings.Contains(got.Focus, "builds on it") {
			t.Errorf("Brief() focus = %q, want no word about what builds on it", got.Focus)
		}
	})

	t.Run("a step from nothing", func(t *testing.T) {
		t.Parallel()
		start := step
		start.From = catalog.None
		got, err := rules.Brief(t.Context(), learning.BriefRequest{Step: start})
		if err != nil {
			t.Fatalf("Brief() error: %v", err)
		}
		if strings.Contains(got.Focus, "already") {
			t.Errorf("Brief() focus = %q, want no word about a level the person has", got.Focus)
		}
	})

	t.Run("the skill that takes the most off the step is the one named", func(t *testing.T) {
		t.Parallel()
		two := step
		two.Credits = []planner.Credit{
			{From: id(t, c, "TypeScript"), Level: catalog.Advanced, Share: 0.3, Note: "Types carry over."},
			{From: js, Level: catalog.Expert, Share: 0.1, Note: "Control flow carries over."},
		}
		got, err := rules.Brief(t.Context(), learning.BriefRequest{Step: two})
		if err != nil {
			t.Fatalf("Brief() error: %v", err)
		}
		if !strings.Contains(got.Focus, "You know TypeScript, which covers part of the way. Types carry over.") || strings.Contains(got.Focus, "JavaScript") {
			t.Errorf("Brief() focus = %q, want the first skill of the step's credits and no other", got.Focus)
		}
	})

	t.Run("a skill that will be known by then", func(t *testing.T) {
		t.Parallel()
		later := step
		later.Credits = []planner.Credit{{From: js, Level: catalog.Intermediate, Planned: true, Note: "Most of it."}}
		got, err := rules.Brief(t.Context(), learning.BriefRequest{Step: later})
		if err != nil {
			t.Fatalf("Brief() error: %v", err)
		}
		if !strings.Contains(got.Focus, "By then you will know JavaScript") {
			t.Errorf("Brief() focus = %q, want it to say the skill comes earlier on the path", got.Focus)
		}
	})

	t.Run("every level a step can lead to", func(t *testing.T) {
		t.Parallel()
		for _, level := range catalog.Levels() {
			got, err := rules.Brief(t.Context(), learning.BriefRequest{Step: planner.Step{Skill: golang, To: level}})
			if err != nil {
				t.Errorf("Brief() to %s error: %v", level, err)
				continue
			}
			if got.Focus == "" || len(got.Practice) == 0 || len(got.DoneWhen) < 2 {
				t.Errorf("Brief() to %s is incomplete: %+v", level, got)
			}
		}
	})

	t.Run("a step that leads nowhere", func(t *testing.T) {
		t.Parallel()
		if _, err := rules.Brief(t.Context(), learning.BriefRequest{Step: planner.Step{Skill: golang}}); err == nil {
			t.Error("Brief() for a step to no level: no error")
		}
	})
}
