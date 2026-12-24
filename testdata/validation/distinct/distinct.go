// Package distinct holds the cases of rule.Distinct, which compares the elements
// that a rule.Each gives it. Outside of one it has nothing to compare, and never
// fails. The framework says nothing of that, so the wants are in our words. The
// value of each case holds another twice: a rule with a want passes all the
// same, and one without must fail.
package distinct

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	. "go.laravel.com/validation/rule"
)

// A Case validates a form with a rule on one field.
type Case = func(ctx context.Context) (validation.Errors, error)

// yes is a condition that the analyzer can't read.
var yes = true

type author struct {
	Name  string
	Names []string
}

type post struct {
	Tags    []string `json:"tags"`
	Pair    [2]int
	List    *[]string
	Labels  validation.Sometimes[[]string]
	Meta    map[string]string
	Lines   [][]string
	Authors []author
	Any     []any
	Extra   any
	Author  author

	Scores  map[int]int
	Raw     []byte
	Title   string
	Starred []string `json:"a*b"`
}

// Written are the ways to write the rule.
var Written = []Case{
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.tags never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, Distinct)) // want `rule\.Distinct on distinct\.post\.tags never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, (rule.Distinct))) // want `rule\.Distinct on distinct\.post\.tags never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.Distinct.Message("Wrong."))) // want `rule\.Distinct on distinct\.post\.tags never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.Message(rule.Distinct, "Wrong."))) // want `rule\.Distinct on distinct\.post\.tags never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.When(yes, rule.Distinct))) // want `rule\.Distinct on distinct\.post\.tags never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.Required, rule.Max(3), rule.Distinct, rule.Each(rule.Max(3)))) // want `rule\.Distinct on distinct\.post\.tags never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.Each(rule.Distinct)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, Each(Distinct)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.Each(rule.Distinct.Message("Wrong."))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.Message(rule.Each(rule.Distinct), "Wrong.")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.When(yes, rule.Each(rule.Max(3), rule.When(yes, rule.Distinct)))))
	},
}

// Fields are the fields that the rule is given to.
var Fields = []Case{
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Pair: [2]int{1, 1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Pair, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Pair never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{List: &[]string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.List, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.List never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Labels: validation.Sometimes[[]string]{Value: []string{"a", "a"}, Present: true}}
		return validation.Validate(ctx, &f, rule.Field(&f.Labels, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Labels never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Meta: map[string]string{"a": "b", "c": "b"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Meta, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Meta never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Author: author{Names: []string{"a", "a"}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Author.Names, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Author\.Names never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	// A name with a * in it is no pattern.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Starred: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Starred, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.a\*b never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
	},
	// Distinct compares these elements too, but the fix isn't named for them.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Lines: [][]string{{"a"}, {"a"}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Lines, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Lines never fails, since it compares only the values that one rule\.Each gives it, and here no rule\.Each does$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Authors: []author{{}, {}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Authors, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Authors never fails, since it compares only the values that one rule\.Each gives it, and here no rule\.Each does$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Any: []any{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Any, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Any never fails, since it compares only the values that one rule\.Each gives it, and here no rule\.Each does$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Extra: []any{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Extra, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Extra never fails, since it compares only the values that one rule\.Each gives it, and here no rule\.Each does$`
	},
	// There are no elements to give the rule, or they are the bytes of one value.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Scores: map[int]int{1: 1, 2: 1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Scores, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Scores never fails, since it compares only the values that one rule\.Each gives it, and here no rule\.Each does$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Raw: []byte("aa")}
		return validation.Validate(ctx, &f, rule.Field(&f.Raw, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Raw never fails, since it compares only the values that one rule\.Each gives it, and here no rule\.Each does$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Title: "aa"}
		return validation.Validate(ctx, &f, rule.Field(&f.Title, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Title never fails, since it compares only the values that one rule\.Each gives it, and here no rule\.Each does$`
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Author: author{Name: "aa"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Author, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.Author never fails, since it compares only the values that one rule\.Each gives it, and here no rule\.Each does$`
	},
}

// Elements are fields whose elements the rule compares.
var Elements = []Case{
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Pair: [2]int{1, 1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Pair, rule.Each(rule.Distinct)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{List: &[]string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.List, rule.Each(rule.Distinct)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Labels: validation.Sometimes[[]string]{Value: []string{"a", "a"}, Present: true}}
		return validation.Validate(ctx, &f, rule.Field(&f.Labels, rule.Each(rule.Distinct)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Meta: map[string]string{"a": "b", "c": "b"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Meta, rule.Each(rule.Distinct)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Author: author{Names: []string{"a", "a"}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Author.Names, rule.Each(rule.Distinct)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Lines: [][]string{{"a"}, {"a"}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Lines, rule.Each(rule.Distinct)))
	},
	// It compares an element of any of the lists with one of any other.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Lines: [][]string{{"a"}, {"a"}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Lines, rule.Each(rule.Each(rule.Distinct))))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Authors: []author{{}, {}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Authors, rule.Each(rule.Distinct)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Any: []any{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Any, rule.Each(rule.Distinct)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Extra: []any{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Extra, rule.Each(rule.Distinct)))
	},
}

// Inputs are forms with the input that they were bound from.
var Inputs = []Case{
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		rules := validation.For(&f, rule.Field(&f.Tags, rule.Distinct)) // want `rule\.Distinct on distinct\.post\.tags never fails: outside rule\.Each, it has no other value to compare with; use rule\.Each to check each element$`
		return validation.Validator{Rules: rules}.Validate(ctx, validation.Input{Target: &f, Data: map[string]any{"tags": []any{"a", "a"}}})
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		rules := validation.For(&f, rule.Field(&f.Tags, rule.Each(rule.Distinct)))
		return validation.Validator{Rules: rules}.Validate(ctx, validation.Input{Target: &f, Data: map[string]any{"tags": []any{"a", "a"}}})
	},
}

// line is an item of an order. Its rules are given to each line on its own, so
// the rule doesn't compare the lines with each other.
type line struct {
	SKU string
}

func (l *line) Rules() validation.Rules {
	return validation.For(l, rule.Field(&l.SKU, rule.Distinct)) // want `rule\.Distinct on distinct\.line\.SKU never fails, since it compares only the values that one rule\.Each gives it, and here no rule\.Each does$`
}

type order struct {
	Lines []line
}

// Nested are forms whose items give the rule themselves.
var Nested = []Case{
	func(ctx context.Context) (validation.Errors, error) {
		return validation.Validate(ctx, &order{Lines: []line{{"a"}, {"a"}}})
	},
}
