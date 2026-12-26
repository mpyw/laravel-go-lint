package startup

import (
	"context"
	"testing"

	"go.laravel.com"
)

// Seeds call CallSeeder outside a seeding run.
var Seeds = []func(){
	func() {
		_ = laravel.CallSeeder(context.Background(), "posts") // want `laravel\.CallSeeder needs a seeding run's context: call it from a seeder, with the ctx that its Run received$`
	},
	func() {
		ctx := context.TODO()
		_ = laravel.CallSeeder(ctx, "posts") // want `laravel\.CallSeeder needs a seeding run's context: call it from a seeder, with the ctx that its Run received$`
	},
}

// Seeder is right.
var Seeder = laravel.Seeder{Name: "comments", Run: func(ctx context.Context) error { return laravel.CallSeeder(ctx, "posts") }}

// Of passes the context of a test.
func Of(t *testing.T) {
	_ = laravel.CallSeeder(t.Context(), "posts") // want `laravel\.CallSeeder needs a seeding run's context: call it from a seeder, with the ctx that its Run received$`
}
