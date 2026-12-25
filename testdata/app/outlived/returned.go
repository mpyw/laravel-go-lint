package outlived

import (
	"context"
	"io"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Cleaned is given the error of the work of Returned, so that a case fails in one way
// wherever Laravel runs it. The oracle sets it.
var Cleaned = func(error) {}

// Returned each open a transaction that commits, and give Laravel a function in it to run
// when the handler has returned: as the request finishes, or as its response is made or
// sent.
var Returned = []func(r *web.Request) (*web.Response, error){
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			laravel.OnFinish(tx, func(context.Context) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`

				return nil
			})

			return web.NoContent(), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			laravel.OnFinish(tx, func(ctx context.Context) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`

				return nil
			})

			return web.NoContent(), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			laravel.OnFinish(tx, func(ctx context.Context) error {
				Ran()
				Cleaned(model.Create(ctx, &Order{}))

				return nil
			})

			return web.NoContent(), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			laravel.OnFinishFor(tx, "orders", func(ctx context.Context) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`

				return nil
			})

			return web.NoContent(), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			r.AfterResponse(func() {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use context\.WithoutCancel\(r\) instead of tx, whose transaction has ended\))$`
			})

			return web.NoContent(), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			r.AfterResponse(func() {
				Ran()
				Cleaned(model.Create(context.WithoutCancel(r), &Order{}))
			})

			return web.NoContent(), nil
		})
	},
	// The request isn't what opens the transaction, so the report doesn't name it.
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(context.WithoutCancel(r), func(tx context.Context) (*web.Response, error) {
			r.AfterResponse(func() {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
			})

			return web.NoContent(), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.HTML("").Then(func(r *web.Request, _ *web.Response) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use r instead of tx, whose transaction has ended\))$`

				return nil
			}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.HTML("").Then(func(_ *web.Request, _ *web.Response) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the request of this function literal, and use it instead of tx\))$`

				return nil
			}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.HTML("").Then(func(r *web.Request, _ *web.Response) error {
				Ran()
				Cleaned(model.Create(r, &Order{}))

				return nil
			}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return inertia.Render("Orders", inertia.Props{"count": inertia.Lazy(func(ctx context.Context) (int, error) {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`

				return 1, nil
			})}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return inertia.Render("Orders", inertia.Props{"count": inertia.Optional(func(ctx context.Context) (int, error) {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`

				return 1, nil
			})}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return inertia.Render("Orders", inertia.Props{"count": inertia.Defer(func(ctx context.Context) (int, error) {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`

				return 1, nil
			})}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return inertia.Render("Orders", inertia.Props{"count": inertia.Defer(func(ctx context.Context) (int, error) {
				Ran()
				Cleaned(model.Create(ctx, &Order{}))

				return 1, nil
			}, "slow")}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.Stream(func(io.Writer) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use r instead of tx, whose transaction has ended\))$`

				return nil
			}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.Stream(func(io.Writer) error {
				Ran()
				Cleaned(model.Create(r, &Order{}))

				return nil
			}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(context.WithoutCancel(r), func(tx context.Context) (*web.Response, error) {
			return web.Stream(func(io.Writer) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`

				return nil
			}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.StreamDownload("orders.csv", func(io.Writer) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use r instead of tx, whose transaction has ended\))$`

				return nil
			}).WithHeader("X-Orders", "1"), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.StreamEvents(func(func(web.Event) error) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use r instead of tx, whose transaction has ended\))$`

				return nil
			}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.Events(func(func(web.Event) bool) {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use r instead of tx, whose transaction has ended\))$`
			}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.StreamJSON(func(func(int, error) bool) {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use r instead of tx, whose transaction has ended\))$`
			}), nil
		})
	},
	// The name of the request stands for another value.
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.Stream(func(w io.Writer) error {
				Ran()
				for r := range 1 {
					Cleaned(model.Create(tx, &Order{ID: int64(r + 1)})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
				}

				return nil
			}), nil
		})
	},
	// No request is in sight.
	func(r *web.Request) (*web.Response, error) { return report(r) },
	func(r *web.Request) (*web.Response, error) { return web.NoContent(), settle(r) },
	// The transaction around the one that registers the function has ended too.
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(outer context.Context) (*web.Response, error) {
			err := db.Transaction(outer, func(inner context.Context) error {
				laravel.OnFinish(inner, func(ctx context.Context) error {
					Ran()
					Cleaned(model.Create(outer, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of outer, whose transaction has ended\))$`

					return nil
				})

				return nil
			})

			return web.NoContent(), err
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(outer context.Context) (*web.Response, error) {
			err := db.Transaction(outer, func(inner context.Context) error {
				r.AfterResponse(func() {
					Ran()
					Cleaned(model.Create(outer, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use context\.WithoutCancel\(r\) instead of outer, whose transaction has ended\))$`
				})

				return nil
			})

			return web.NoContent(), err
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(outer context.Context) (*web.Response, error) {
			return db.TransactionValue(outer, func(context.Context) (*web.Response, error) {
				return web.Stream(func(io.Writer) error {
					Ran()
					Cleaned(model.Create(outer, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use r instead of outer, whose transaction has ended\))$`

					return nil
				}), nil
			})
		})
	},
	// What waits for the commit runs in the request, and what it registers waits for its end.
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			return web.NoContent(), db.AfterCommit(tx, func(ctx context.Context) error {
				laravel.OnFinish(ctx, func(ctx context.Context) error {
					Ran()
					Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`

					return nil
				})

				return nil
			})
		})
	},
	// Background work has an end of its own, which its transaction comes before.
	func(r *web.Request) (*web.Response, error) {
		laravel.Background(r, func(ctx context.Context) error {
			return db.Transaction(ctx, func(tx context.Context) error {
				laravel.OnFinish(tx, func(ctx context.Context) error {
					Ran()
					Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`

					return nil
				})

				return nil
			})
		})

		return web.NoContent(), nil
	},
	// The function around the call runs at once.
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			_, err := cache.Remember(tx, "computed", time.Hour, func(ctx context.Context) (int, error) {
				laravel.OnFinish(ctx, func(context.Context) error {
					Ran()

					return model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
				})

				return 1, nil
			})

			return web.NoContent(), err
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			func() {
				laravel.OnFinish(tx, func(ctx context.Context) error {
					Ran()

					return model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`
				})
			}()

			return web.NoContent(), nil
		})
	},
	// The function is in a variable that only the call uses.
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			rows := func(io.Writer) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use r instead of tx, whose transaction has ended\))$`

				return nil
			}

			return web.Stream(rows), nil
		})
	},
	// A context with a deadline has the transaction of the one that it is made of.
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
			timed, cancel := context.WithTimeout(tx, time.Minute)
			defer cancel()

			return web.NoContent(), db.AfterCommit(timed, func(ctx context.Context) error {
				Ran()
				Cleaned(model.Create(timed, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of timed, whose transaction has ended\))$`

				return nil
			})
		})
	},
	func(r *web.Request) (*web.Response, error) {
		return db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			ctx, cancel := context.WithTimeout(ctx, time.Minute)
			defer cancel()

			return web.Stream(func(io.Writer) error {
				Ran()
				Cleaned(model.Create(ctx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use r instead of ctx, whose transaction has ended\))$`

				return nil
			}), nil
		})
	},
	func(r *web.Request) (*web.Response, error) {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()

		return db.TransactionValue(ctx, func(tx context.Context) (*web.Response, error) {
			return web.Stream(func(io.Writer) error {
				Ran()
				Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use r instead of tx, whose transaction has ended\))$`

				return nil
			}), nil
		})
	},
}

func report(ctx context.Context) (*web.Response, error) {
	return db.TransactionValue(ctx, func(tx context.Context) (*web.Response, error) {
		return web.Stream(func(io.Writer) error {
			Ran()
			Cleaned(model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`

			return nil
		}), nil
	})
}

// Elsewhere use a transaction of another connection than the function's own context has,
// so the report names no other context. The oracle doesn't run it: its application has one
// connection.
func Elsewhere(r *web.Request) *web.Response {
	_ = db.Transaction(db.Connection(r, "reports"), func(tx context.Context) error {
		laravel.OnFinish(r, func(ctx context.Context) error {
			return model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
		})
		laravel.OnFinish(tx, func(ctx context.Context) error {
			return model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`
		})

		return nil
	})
	_ = db.Transaction(r, func(outer context.Context) error {
		return db.Transaction(db.Connection(outer, "reports"), func(inner context.Context) error {
			laravel.OnFinish(inner, func(ctx context.Context) error {
				return model.Create(outer, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
			})

			return nil
		})
	})
	page, _ := db.TransactionValue(db.Connection(r, "reports"), func(tx context.Context) (*web.Response, error) {
		return inertia.Render("Orders", inertia.Props{"count": inertia.Defer(func(ctx context.Context) (int, error) {
			return model.Query[Order]().Count(tx) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
		})}), nil
	})

	return page
}

func settle(ctx context.Context) error {
	return db.Transaction(ctx, func(outer context.Context) error {
		return db.Transaction(outer, func(inner context.Context) error {
			laravel.OnFinish(inner, func(ctx context.Context) error {
				Ran()

				return model.Create(outer, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of outer, whose transaction has ended\))$`
			})

			return nil
		})
	})
}

// Early register functions that may run while the transaction is open. The oracle runs
// none: whether one fails depends on which is faster.
func Early(r *web.Request) {
	// The response may be sent already, and then AfterResponse runs its function at once.
	r.Background(func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			r.AfterResponse(func() { _ = model.Create(tx, &Order{}) })

			return nil
		})
	})
	r.AfterResponse(func() {
		_ = db.Transaction(context.WithoutCancel(r), func(tx context.Context) error {
			r.AfterResponse(func() { _ = model.Create(tx, &Order{}) })

			return nil
		})
	})
	// The work may end before the transaction around it.
	_ = db.Transaction(r, func(tx context.Context) error {
		r.Background(func(ctx context.Context) error {
			laravel.OnFinish(ctx, func(context.Context) error { return model.Create(tx, &Order{}) })

			return nil
		})

		return nil
	})
	// The work is in a variable, and may start after the response.
	work := func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			r.AfterResponse(func() { _ = model.Create(tx, &Order{}) })

			return nil
		})
	}
	r.Background(work)
	// The request ends on its own, not after the goroutine.
	go func() {
		_ = db.Transaction(context.WithoutCancel(r), func(tx context.Context) error {
			laravel.OnFinish(tx, func(context.Context) error { return model.Create(tx, &Order{}) })

			return nil
		})
	}()
	// A variable with a second use may be called at once.
	_ = db.Transaction(r, func(tx context.Context) error {
		save := func(context.Context) error { return model.Create(tx, &Order{}) }
		laravel.OnFinish(tx, save)

		return save(tx)
	})
}

// Served registers a route in a transaction, as a test may, which is open while the route
// answers. A transaction of the route itself has ended.
func Served(ctx context.Context, routes *routing.Router) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		routes.Get("/orders", func(*web.Request) *web.Response {
			return web.Stream(func(io.Writer) error { return model.Create(tx, &Order{}) })
		})
		routes.Get("/count", func(r *web.Request) *web.Response {
			_ = db.Transaction(r, func(own context.Context) error {
				r.AfterResponse(func() {
					_ = model.Create(own, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use context\.WithoutCancel\(r\) instead of own, whose transaction has ended\))$`
				})

				return nil
			})

			return web.NoContent()
		})

		return nil
	})
}

// Announced registers a function for the end of what ctx comes from, not of the work.
func Announced(ctx context.Context) {
	laravel.Background(ctx, func(context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			laravel.OnFinish(tx, func(context.Context) error { return model.Create(tx, &Order{}) })

			return nil
		})
	})
}
