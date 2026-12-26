// Package faker holds the cases of the calls of a factory's faker that panic for
// their constant arguments. The oracle runs each and holds its panic to the
// case's want.
package faker

import (
	"math"
	"time"

	"go.laravel.com/factory"
)

const none = -1

var fake = &factory.Faker{}

type seeder struct{ *factory.Faker }

func bounds() (int, int) { return 1, 2 }

func picked() (*factory.Faker, int, int) { return fake, 1, 2 }

func ranged() (*factory.Faker, int, int) { return fake, 1, 2 }

func counted() (*factory.Faker, int) { return fake, 1 }

// Calls are the calls that panic.
var Calls = []func(){
	func() { fake.Words(-1) },                             // want `Words requires a non-negative count`
	func() { fake.Paragraphs(none) },                      // want `Paragraphs requires a non-negative count`
	func() { fake.Alphanumeric(-8) },                      // want `Alphanumeric requires a non-negative length`
	func() { fake.Unique().Alphanumeric(-8) },             // want `Unique\(\)\.Alphanumeric requires a non-negative length`
	func() { fake.Past(-time.Hour) },                      // want `Past requires a non-negative duration`
	func() { fake.Future(-1) },                            // want `Future requires a non-negative duration`
	func() { fake.PastDate(-24 * time.Hour) },             // want `PastDate requires a non-negative duration`
	func() { fake.FutureDate(-24 * time.Hour) },           // want `FutureDate requires a non-negative duration`
	func() { fake.Number(10, 1) },                         // want `Number requires low to be less than or equal to high`
	func() { fake.Unique().Number(10, 1) },                // want `Unique\(\)\.Number requires low to be less than or equal to high`
	func() { fake.Float(1.5, 1) },                         // want `Float requires low to be less than or equal to high`
	func() { fake.Decimal(1, 10, 19) },                    // want `Decimal supports 0 to 18 decimal places`
	func() { fake.Decimal(10, 1, -1) },                    // want `Decimal supports 0 to 18 decimal places`
	func() { fake.Decimal(10, 1, 2) },                     // want `Decimal requires low to be less than or equal to high`
	func() { fake.Decimal(1, 100, 17) },                   // want `Decimal range overflows when scaled`
	func() { fake.Decimal(-100, 1, 17) },                  // want `Decimal range overflows when scaled`
	func() { fake.Pick[string]() },                        // want `Pick needs at least one item`
	func() { (*factory.Faker).Words(fake, -1) },           // want `Words requires a non-negative count`
	func() { (*factory.Faker).Pick[int](fake) },           // want `Pick needs at least one item`
	func() { factory.Unique.Number(fake.Unique(), 2, 1) }, // want `Unique\(\)\.Number requires low to be less than or equal to high`
	func() { seeder.Pick[int](seeder{fake}) },             // want `Pick needs at least one item`
	func() { seeder{fake}.Number(2, 1) },                  // want `Number requires low to be less than or equal to high`
}

// Silent are the calls that return.
var Silent = []func(){
	func() { fake.Words(0) },
	func() { fake.Past(0) },
	func() { fake.Number(1, 1) },
	func() { fake.Number(bounds()) },
	func() { fake.Unique().Number(-5, -4) },
	func() { fake.Float(1, 1) },
	func() { fake.Float(0.1, 0.1000000000000000000001) },
	func() { fake.Decimal(-9, 9, 18) },
	func() { fake.Pick("a") },
	func() { fake.Pick([]int{1}...) },
	func() { fake.Name() },
	func() { fake.Boolean(-1) },
	func() { (*factory.Faker).Words(fake, 1) },
	func() { (*factory.Faker).Words(counted()) },
	func() { (*factory.Faker).Number(ranged()) },
	func() { (*factory.Faker).Pick[int](picked()) },
	func() { fake.Pick(bounds()) },
}

// Unsure are calls whose arguments aren't constants. The analyzer leaves them
// alone, also when they panic.
func Unsure(n int, d time.Duration, items []string) {
	fake.Words(n)
	fake.Past(d)
	fake.Number(10, n)
	fake.Number(n, 1)
	fake.Float(math.Inf(1), 1)
	fake.Decimal(10, 1, n)
	fake.Decimal(int64(n), 1, 2)
	fake.Pick(items...)
	words := fake.Words
	words(-1)
}
