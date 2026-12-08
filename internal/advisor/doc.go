// Package advisor reads a project description and writes advice on a step:
// the two jobs package learning hands to a language model.
//
// [Claude] asks a model, through Anthropic's API. [Rules] does both jobs
// from the catalog alone. [Fallback] puts a model in front of the rules:
// the model is asked first, within a time limit, and when it cannot answer
// the rules do, with a notice that says why. A path never waits on a model,
// because planning does not go through this package at all.
package advisor
