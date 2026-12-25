package bounds

import (
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// low and high may change.
var low, high = 10, 1

func pair() (int, int) { return low, high }

// Unsure are the rules whose arguments the analyzer can't read.
func Unsure(r *web.Request) {
	var f post
	password := rule.Password.Min(12)
	r.ValidateInto(&f,
		rule.Field(&f.Age, rule.Between(low, high), rule.Between(10, high), rule.Between(pair()), rule.MultipleOf(low)),
		rule.Field(&f.Password, password.Max(8), rule.Password.Min(low).Max(8), rule.Password.Min(12).Max(low),
			rule.PasswordRule.Max(rule.Password, 6), rule.PasswordRule{}.Max(6)))
}
