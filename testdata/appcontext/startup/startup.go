// Package startup holds the cases of ViewFuncs, whose context has no application while
// the application starts. The oracle starts an application with each of Options and
// Silent, and renders no view.
package startup

import (
	"context"
	"html/template"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/queue"
)

type job struct{}

func (job) Handle(context.Context) error { return nil }

// Options panic while the application starts.
var Options = []laravel.Options{
	{ViewFuncs: func(ctx context.Context) template.FuncMap {
		name := config.From(ctx).App.Name // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(ViewFuncs runs at startup without the app: call it in a returned function\))$`

		return template.FuncMap{"app_name": func() string { return name }}
	}},
	{ViewFuncs: func(ctx context.Context) template.FuncMap {
		if config.From(ctx).App.Debug { // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(ViewFuncs runs at startup without the app: call it in a returned function\))$`
			return nil
		}

		return template.FuncMap{}
	}},
	{ViewFuncs: (func(ctx context.Context) template.FuncMap {
		{
			_ = []string{config.From(ctx).App.Name} // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(ViewFuncs runs at startup without the app: call it in a returned function\))$`
		}

		return nil
	})},
	{ViewFuncs: func(ctx context.Context) template.FuncMap {
		_, _ = queue.NewChain(job{}).Dispatch(ctx) // want `a queue\.NewChain dispatch needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(ViewFuncs runs at startup without the app: call it in a returned function\))$`

		return nil
	}},
}

// Assigned gives the literal to a field.
func Assigned() (options laravel.Options) {
	options.ViewFuncs = func(ctx context.Context) template.FuncMap {
		var name = config.From(ctx).App.Name // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(ViewFuncs runs at startup without the app: call it in a returned function\))$`

		return template.FuncMap{"app_name": func() string { return name }}
	}

	return options
}

// Register gives the literal to a registrar.
func Register(app *laravel.Registrar) {
	app.ViewFuncs(func(ctx context.Context) template.FuncMap {
		config.From(ctx) // want `config\.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client\.Context\(\) in a test, not context\.Background\(\) or t\.Context\(\)(?<hint> \(ViewFuncs runs at startup without the app: call it in a returned function\))$`

		return nil
	})
}

// Silent start, or nothing here is certain.
var Silent = []laravel.Options{
	{ViewFuncs: func(ctx context.Context) template.FuncMap {
		return template.FuncMap{"app_name": func() string { return config.From(ctx).App.Name }}
	}},
	{ViewFuncs: func(ctx context.Context) template.FuncMap {
		if ctx != context.Background() {
			config.From(ctx)
		}

		return nil
	}},
	{ViewFuncs: func(ctx context.Context) template.FuncMap {
		if ctx == context.Background() {
			return nil
		}
		config.From(ctx)

		return nil
	}},
	{ViewFuncs: func(ctx context.Context) template.FuncMap {
		defer func() { _ = recover() }()
		config.From(ctx)

		return nil
	}},
	{ViewFuncs: func(ctx context.Context) template.FuncMap {
		_ = ctx == context.Background() || config.From(ctx) == nil

		return nil
	}},
	{ViewFuncs: func(ctx context.Context) template.FuncMap {
		for ctx != context.Background() {
			config.From(ctx)
		}

		return nil
	}},
	{ViewFuncs: named},
}

// named is also the ViewFuncs of an application, but any code may call it.
func named(ctx context.Context) template.FuncMap {
	return template.FuncMap{}
}

// Changed gives the call another context than its parameter's.
func Changed(app context.Context) laravel.Options {
	return laravel.Options{ViewFuncs: func(ctx context.Context) template.FuncMap {
		ctx = app
		config.From(ctx)

		return nil
	}}
}

// Unnamed has no name for its context.
func Unnamed(app context.Context) laravel.Options {
	return laravel.Options{ViewFuncs: func(context.Context) template.FuncMap {
		config.From(app)

		return nil
	}}
}

// Plain is no ViewFuncs.
var Plain = func(ctx context.Context) template.FuncMap {
	config.From(ctx)

	return nil
}
