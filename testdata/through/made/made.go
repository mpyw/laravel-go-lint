// Package made holds values and types of every area of the framework, which package used
// takes from here. Nobody runs it.
package made

import (
	"go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/cache"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/numeric"
	"go.laravel.com/routing"
	"go.laravel.com/schedule"
	"go.laravel.com/search"
	"go.laravel.com/sms"
	"go.laravel.com/storage"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"example.com/app/model/models"
)

// The types that package used names.
type (
	Blueprint = db.Blueprint
	Channels  = routing.Channels
	Console   = console.Console
	Props     = inertia.Props
	Messages  = notification.Messages
	Request   = web.Request
	Response  = web.Response
	Router    = routing.Router
	Run       = workflow.Run
	Schema    = ai.Schema
	Tick      = laravel.Tick
	Schedule  = schedule.Schedule
	Text      = sms.Text
)

// The values that package used calls.
var (
	Billing = ai.Agent("billing")
	Asked   = ai.Prompt("q")
	Posts   = model.Query[models.Post]()
	Rows    = db.Table("posts")
	Found   = search.Query[models.Post]("q")
	Store   = cache.Use("redis")
	Disk    = storage.Use("local")
	Price   = numeric.MustParse("1.5")
	Routes  = routing.New()
)
