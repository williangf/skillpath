// Package catalog holds the skill graph the service plans against.
//
// The graph starts from the hackathon's skills.json, used exactly as it was
// handed out, and adds a curated overlay with what that file does not say:
// which skills have to come first, how long each one takes to learn, and
// which skills make another one faster to pick up.
package catalog
