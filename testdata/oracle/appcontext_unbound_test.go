package oracle_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/broadcast"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/pagination"
	"go.laravel.com/process"
	"go.laravel.com/queue"
	"go.laravel.com/sms"
	"go.laravel.com/storage"
)

// A gadget is a model with a relationship.
type gadget struct {
	ID      int64
	Name    string
	Votes   int64
	ThingID int64
	Thing   *thing `model:"belongs_to"`
}

// makers has a call of each function that makes a receiver without an
// application, and one that gives each receiver that a method makes.
var makers = map[string]func() any{
	"(*go.laravel.com/cache.Cache).Lock of go.laravel.com/cache.Memo": func() any { return cache.Memo().Lock("n", time.Hour) },
	"(*go.laravel.com/cache.Cache).Lock of go.laravel.com/cache.Use":  func() any { return cache.Use("n").Lock("n", time.Hour) },
	"go.laravel.com/broadcast.OnConnection":                           func() any { return broadcast.OnConnection("") },
	"go.laravel.com/broadcast.OnQueue":                                func() any { return broadcast.OnQueue("") },
	"go.laravel.com/broadcast.Via":                                    func() any { return broadcast.Via("") },
	"go.laravel.com/cache.Lock":                                       func() any { return cache.Lock("n", time.Hour) },
	"go.laravel.com/cache.Memo":                                       func() any { return cache.Memo() },
	"go.laravel.com/cache.Use":                                        func() any { return cache.Use("n") },
	"go.laravel.com/db.Table":                                         func() any { return db.Table("n") },
	"go.laravel.com/db.TableSub":                                      func() any { return db.TableSub(db.Table("others"), "a") },
	"go.laravel.com/httpclient.Accept":                                func() any { return httpclient.Accept("") },
	"go.laravel.com/httpclient.AcceptJSON":                            func() any { return httpclient.AcceptJSON() },
	"go.laravel.com/httpclient.AfterResponse":                         func() any { return httpclient.AfterResponse(nil) },
	"go.laravel.com/httpclient.Attach":                                func() any { return httpclient.Attach("", httpclient.Attachment{}) },
	"go.laravel.com/httpclient.BaseURL":                               func() any { return httpclient.BaseURL("") },
	"go.laravel.com/httpclient.BasicAuth":                             func() any { return httpclient.BasicAuth("", "") },
	"go.laravel.com/httpclient.BeforeSending":                         func() any { return httpclient.BeforeSending(nil) },
	"go.laravel.com/httpclient.Body":                                  func() any { return httpclient.Body(nil, "") },
	"go.laravel.com/httpclient.BodyFile":                              func() any { return httpclient.BodyFile("", "") },
	"go.laravel.com/httpclient.CheckRedirect":                         func() any { return httpclient.CheckRedirect(nil) },
	"go.laravel.com/httpclient.ConnectTimeout":                        func() any { return httpclient.ConnectTimeout(0) },
	"go.laravel.com/httpclient.EnsureSuccessful":                      func() any { return httpclient.EnsureSuccessful() },
	"go.laravel.com/httpclient.Form":                                  func() any { return httpclient.Form(nil) },
	"go.laravel.com/httpclient.Header":                                func() any { return httpclient.Header("", "") },
	"go.laravel.com/httpclient.JSON":                                  func() any { return httpclient.JSON(nil) },
	"go.laravel.com/httpclient.Query":                                 func() any { return httpclient.Query(nil) },
	"go.laravel.com/httpclient.QueryParam":                            func() any { return httpclient.QueryParam("", "") },
	"go.laravel.com/httpclient.RedactURL":                             func() any { return httpclient.RedactURL() },
	"go.laravel.com/httpclient.Retry":                                 func() any { return httpclient.Retry(1) },
	"go.laravel.com/httpclient.RetryWhen":                             func() any { return httpclient.RetryWhen(nil) },
	"go.laravel.com/httpclient.Timeout":                               func() any { return httpclient.Timeout(0) },
	"go.laravel.com/httpclient.Token":                                 func() any { return httpclient.Token("") },
	"go.laravel.com/httpclient.TotalTimeout":                          func() any { return httpclient.TotalTimeout(0) },
	"go.laravel.com/httpclient.Transport":                             func() any { return httpclient.Transport(nil) },
	"go.laravel.com/httpclient.URLParameters":                         func() any { return httpclient.URLParameters() },
	"go.laravel.com/httpclient.UserAgent":                             func() any { return httpclient.UserAgent("") },
	"go.laravel.com/mail.Locale":                                      func() any { return mail.Locale("") },
	"go.laravel.com/mail.To":                                          func() any { return mail.To() },
	"go.laravel.com/mail.Use":                                         func() any { return mail.Use("") },
	"go.laravel.com/model.Query":                                      func() any { return model.Query[gadget]() },
	"go.laravel.com/notification.Delay":                               func() any { return notification.Delay(0) },
	"go.laravel.com/notification.Locale":                              func() any { return notification.Locale("") },
	"go.laravel.com/notification.OnConnection":                        func() any { return notification.OnConnection("") },
	"go.laravel.com/notification.OnQueue":                             func() any { return notification.OnQueue("") },
	"go.laravel.com/process.Dir":                                      func() any { return process.Dir("") },
	"go.laravel.com/process.EnsureSuccessful":                         func() any { return process.EnsureSuccessful() },
	"go.laravel.com/process.Env":                                      func() any { return process.Env("", "") },
	"go.laravel.com/process.IdleTimeout":                              func() any { return process.IdleTimeout(0) },
	"go.laravel.com/process.Input":                                    func() any { return process.Input("") },
	"go.laravel.com/process.Quietly":                                  func() any { return process.Quietly() },
	"go.laravel.com/process.Stderr":                                   func() any { return process.Stderr(nil) },
	"go.laravel.com/process.Stdout":                                   func() any { return process.Stdout(nil) },
	"go.laravel.com/process.Timeout":                                  func() any { return process.Timeout(0) },
	"go.laravel.com/process.UnsetEnv":                                 func() any { return process.UnsetEnv("") },
	"go.laravel.com/process.WithoutInheritingEnv":                     func() any { return process.WithoutInheritingEnv() },
	"go.laravel.com/queue.DeduplicationID":                            func() any { return queue.DeduplicationID("") },
	"go.laravel.com/queue.Delay":                                      func() any { return queue.Delay(0) },
	"go.laravel.com/queue.DelayUntil":                                 func() any { return queue.DelayUntil(time.Time{}) },
	"go.laravel.com/queue.NewBatch":                                   func() any { return queue.NewBatch() },
	"go.laravel.com/queue.NewChain":                                   func() any { return queue.NewChain() },
	"go.laravel.com/queue.OnConnection":                               func() any { return queue.OnConnection("") },
	"go.laravel.com/queue.OnGroup":                                    func() any { return queue.OnGroup("") },
	"go.laravel.com/queue.OnQueue":                                    func() any { return queue.OnQueue("") },
	"go.laravel.com/sms.To":                                           func() any { return sms.To("") },
	"go.laravel.com/sms.Use":                                          func() any { return sms.Use("") },
	"go.laravel.com/storage.Use":                                      func() any { return storage.Use("n") },
}

// on gives f the receiver that it is for.
func on[R, V any](f func(R) V) func(any) any { return func(r any) any { return f(r.(R)) } }

// steps has a call of each method that gives another such receiver.
var steps = map[string]func(any) any{
	"(*go.laravel.com/broadcast.Broadcaster).OnConnection": on(func(r *broadcast.Broadcaster) any { return r.OnConnection("") }),
	"(*go.laravel.com/broadcast.Broadcaster).OnQueue":      on(func(r *broadcast.Broadcaster) any { return r.OnQueue("") }),
	"(*go.laravel.com/broadcast.Broadcaster).Via":          on(func(r *broadcast.Broadcaster) any { return r.Via("") }),
	"(*go.laravel.com/cache.Cache).Lock":                   on(func(r *cache.Cache) any { return r.Lock("", time.Hour) }),
	"(*go.laravel.com/cache.Cache).Memo":                   on(func(r *cache.Cache) any { return r.Memo() }),
	"(*go.laravel.com/db.Query).CrossJoin":                 on(func(r *db.Query) any { return r.CrossJoin("others") }),
	"(*go.laravel.com/db.Query).Distinct":                  on(func(r *db.Query) any { return r.Distinct() }),
	"(*go.laravel.com/db.Query).ForPage":                   on(func(r *db.Query) any { return r.ForPage(1, 1) }),
	"(*go.laravel.com/db.Query).GroupBy":                   on(func(r *db.Query) any { return r.GroupBy("id") }),
	"(*go.laravel.com/db.Query).Having":                    on(func(r *db.Query) any { return r.Having("id", "=", 1) }),
	"(*go.laravel.com/db.Query).HavingRaw":                 on(func(r *db.Query) any { return r.HavingRaw("1 = 1") }),
	"(*go.laravel.com/db.Query).InOrderOf":                 on(func(r *db.Query) any { return r.InOrderOf("id", 1) }),
	"(*go.laravel.com/db.Query).InRandomOrder":             on(func(r *db.Query) any { return r.InRandomOrder() }),
	"(*go.laravel.com/db.Query).Join":                      on(func(r *db.Query) any { return r.Join("others", "id", "=", "id") }),
	"(*go.laravel.com/db.Query).JoinOn": on(func(r *db.Query) any {
		return r.JoinOn("others", func(q *db.Query) *db.Query { return q.WhereColumn("id", "=", "id") })
	}),
	"(*go.laravel.com/db.Query).JoinSub": on(func(r *db.Query) any { return r.JoinSub(db.Table("others"), "a", "id", "=", "id") }),
	"(*go.laravel.com/db.Query).JoinSubOn": on(func(r *db.Query) any {
		return r.JoinSubOn(db.Table("others"), "a", func(q *db.Query) *db.Query { return q.WhereColumn("id", "=", "id") })
	}),
	"(*go.laravel.com/db.Query).Latest":   on(func(r *db.Query) any { return r.Latest("id") }),
	"(*go.laravel.com/db.Query).LeftJoin": on(func(r *db.Query) any { return r.LeftJoin("others", "id", "=", "id") }),
	"(*go.laravel.com/db.Query).LeftJoinOn": on(func(r *db.Query) any {
		return r.LeftJoinOn("others", func(q *db.Query) *db.Query { return q.WhereColumn("id", "=", "id") })
	}),
	"(*go.laravel.com/db.Query).LeftJoinSub":        on(func(r *db.Query) any { return r.LeftJoinSub(db.Table("others"), "a", "id", "=", "id") }),
	"(*go.laravel.com/db.Query).Limit":              on(func(r *db.Query) any { return r.Limit(1) }),
	"(*go.laravel.com/db.Query).LimitPer":           on(func(r *db.Query) any { return r.LimitPer("id") }),
	"(*go.laravel.com/db.Query).LockForNoKeyUpdate": on(func(r *db.Query) any { return r.LockForNoKeyUpdate() }),
	"(*go.laravel.com/db.Query).LockOnly":           on(func(r *db.Query) any { return r.LockOnly("n") }),
	"(*go.laravel.com/db.Query).LockForUpdate":      on(func(r *db.Query) any { return r.LockForUpdate() }),
	"(*go.laravel.com/db.Query).NoWait":             on(func(r *db.Query) any { return r.NoWait() }),
	"(*go.laravel.com/db.Query).Offset":             on(func(r *db.Query) any { return r.Offset(1) }),
	"(*go.laravel.com/db.Query).Oldest":             on(func(r *db.Query) any { return r.Oldest("id") }),
	"(*go.laravel.com/db.Query).OrHaving":           on(func(r *db.Query) any { return r.OrHaving("id", "=", 1) }),
	"(*go.laravel.com/db.Query).OrWhere":            on(func(r *db.Query) any { return r.OrWhere("id", "=", 1) }),
	"(*go.laravel.com/db.Query).OrWhereEq":          on(func(r *db.Query) any { return r.OrWhereEq("id", 1) }),
	"(*go.laravel.com/db.Query).OrWhereGe":          on(func(r *db.Query) any { return r.OrWhereGe("id", 1) }),
	"(*go.laravel.com/db.Query).OrWhereGroup": on(func(r *db.Query) any {
		return r.OrWhereGroup(func(q *db.Query) *db.Query { return q.WhereEq("id", 1) })
	}),
	"(*go.laravel.com/db.Query).OrWhereGt":             on(func(r *db.Query) any { return r.OrWhereGt("id", 1) }),
	"(*go.laravel.com/db.Query).OrWhereLe":             on(func(r *db.Query) any { return r.OrWhereLe("id", 1) }),
	"(*go.laravel.com/db.Query).OrWhereLike":           on(func(r *db.Query) any { return r.OrWhereLike("id", "a", false) }),
	"(*go.laravel.com/db.Query).OrWhereLt":             on(func(r *db.Query) any { return r.OrWhereLt("id", 1) }),
	"(*go.laravel.com/db.Query).OrWhereNe":             on(func(r *db.Query) any { return r.OrWhereNe("id", 1) }),
	"(*go.laravel.com/db.Query).OrWhereNotLike":        on(func(r *db.Query) any { return r.OrWhereNotLike("id", "a", false) }),
	"(*go.laravel.com/db.Query).OrWhereRaw":            on(func(r *db.Query) any { return r.OrWhereRaw("1 = 1") }),
	"(*go.laravel.com/db.Query).OrderBy":               on(func(r *db.Query) any { return r.OrderBy("id") }),
	"(*go.laravel.com/db.Query).OrderByDesc":           on(func(r *db.Query) any { return r.OrderByDesc("id") }),
	"(*go.laravel.com/db.Query).OrderByDirection":      on(func(r *db.Query) any { return r.OrderByDirection("id", 0) }),
	"(*go.laravel.com/db.Query).OrderByRaw":            on(func(r *db.Query) any { return r.OrderByRaw("1 = 1") }),
	"(*go.laravel.com/db.Query).OrderByRelevance":      on(func(r *db.Query) any { return r.OrderByRelevance(db.FullText{Columns: []string{"name"}, Terms: "a"}) }),
	"(*go.laravel.com/db.Query).OrderBySub":            on(func(r *db.Query) any { return r.OrderBySub(db.Table("others")) }),
	"(*go.laravel.com/db.Query).OrderBySubDesc":        on(func(r *db.Query) any { return r.OrderBySubDesc(db.Table("others")) }),
	"(*go.laravel.com/db.Query).OrderByVectorDistance": on(func(r *db.Query) any { return r.OrderByVectorDistance("id", []float32{1}) }),
	"(*go.laravel.com/db.Query).Reorder":               on(func(r *db.Query) any { return r.Reorder() }),
	"(*go.laravel.com/db.Query).Reselect":              on(func(r *db.Query) any { return r.Reselect("id") }),
	"(*go.laravel.com/db.Query).RightJoin":             on(func(r *db.Query) any { return r.RightJoin("others", "id", "=", "id") }),
	"(*go.laravel.com/db.Query).RightJoinOn": on(func(r *db.Query) any {
		return r.RightJoinOn("others", func(q *db.Query) *db.Query { return q.WhereColumn("id", "=", "id") })
	}),
	"(*go.laravel.com/db.Query).Select":            on(func(r *db.Query) any { return r.Select("id") }),
	"(*go.laravel.com/db.Query).SelectExists":      on(func(r *db.Query) any { return r.SelectExists(db.Table("others"), "a") }),
	"(*go.laravel.com/db.Query).SelectRaw":         on(func(r *db.Query) any { return r.SelectRaw("1 = 1") }),
	"(*go.laravel.com/db.Query).SelectSub":         on(func(r *db.Query) any { return r.SelectSub(db.Table("others"), "a") }),
	"(*go.laravel.com/db.Query).SharedLock":        on(func(r *db.Query) any { return r.SharedLock() }),
	"(*go.laravel.com/db.Query).SkipLocked":        on(func(r *db.Query) any { return r.SkipLocked() }),
	"(*go.laravel.com/db.Query).Where":             on(func(r *db.Query) any { return r.Where("id", "=", 1) }),
	"(*go.laravel.com/db.Query).WhereAfterToday":   on(func(r *db.Query) any { return r.WhereAfterToday("id") }),
	"(*go.laravel.com/db.Query).WhereBeforeToday":  on(func(r *db.Query) any { return r.WhereBeforeToday("id") }),
	"(*go.laravel.com/db.Query).WhereBetween":      on(func(r *db.Query) any { return r.WhereBetween("id", 1, 1) }),
	"(*go.laravel.com/db.Query).WhereColumn":       on(func(r *db.Query) any { return r.WhereColumn("id", "=", "id") }),
	"(*go.laravel.com/db.Query).WhereContains":     on(func(r *db.Query) any { return r.WhereContains("id", "a") }),
	"(*go.laravel.com/db.Query).WhereContainsIf":   on(func(r *db.Query) any { return r.WhereContainsIf(true, "id", "a") }),
	"(*go.laravel.com/db.Query).WhereDate":         on(func(r *db.Query) any { return r.WhereDate("id", "=", "2026-01-02") }),
	"(*go.laravel.com/db.Query).WhereDay":          on(func(r *db.Query) any { return r.WhereDay("id", "=", 0) }),
	"(*go.laravel.com/db.Query).WhereDistinctFrom": on(func(r *db.Query) any { return r.WhereDistinctFrom("id", 1) }),
	"(*go.laravel.com/db.Query).WhereEq":           on(func(r *db.Query) any { return r.WhereEq("id", 1) }),
	"(*go.laravel.com/db.Query).WhereEqIf":         on(func(r *db.Query) any { return r.WhereEqIf(true, "id", 1) }),
	"(*go.laravel.com/db.Query).WhereExists":       on(func(r *db.Query) any { return r.WhereExists(db.Table("others")) }),
	"(*go.laravel.com/db.Query).WhereFullText":     on(func(r *db.Query) any { return r.WhereFullText(db.FullText{Columns: []string{"name"}, Terms: "a"}) }),
	"(*go.laravel.com/db.Query).WhereFuture":       on(func(r *db.Query) any { return r.WhereFuture("id") }),
	"(*go.laravel.com/db.Query).WhereGe":           on(func(r *db.Query) any { return r.WhereGe("id", 1) }),
	"(*go.laravel.com/db.Query).WhereGroup":        on(func(r *db.Query) any { return r.WhereGroup(func(q *db.Query) *db.Query { return q.WhereEq("id", 1) }) }),
	"(*go.laravel.com/db.Query).WhereGroupOn": on(func(r *db.Query) any {
		return r.WhereGroupOn(func(_ *db.DB, q *db.Query) *db.Query { return q.WhereEq("id", 1) })
	}),
	"(*go.laravel.com/db.Query).WhereGt":                   on(func(r *db.Query) any { return r.WhereGt("id", 1) }),
	"(*go.laravel.com/db.Query).WhereIn":                   on(func(r *db.Query) any { return r.WhereIn("id", []int64{1}) }),
	"(*go.laravel.com/db.Query).WhereJSONContains":         on(func(r *db.Query) any { return r.WhereJSONContains("id", 1) }),
	"(*go.laravel.com/db.Query).WhereJSONContainsKey":      on(func(r *db.Query) any { return r.WhereJSONContainsKey("name->a") }),
	"(*go.laravel.com/db.Query).WhereJSONDoesntContain":    on(func(r *db.Query) any { return r.WhereJSONDoesntContain("id", 1) }),
	"(*go.laravel.com/db.Query).WhereJSONDoesntContainKey": on(func(r *db.Query) any { return r.WhereJSONDoesntContainKey("name->a") }),
	"(*go.laravel.com/db.Query).WhereJSONLength":           on(func(r *db.Query) any { return r.WhereJSONLength("id", "=", 0) }),
	"(*go.laravel.com/db.Query).WhereLe":                   on(func(r *db.Query) any { return r.WhereLe("id", 1) }),
	"(*go.laravel.com/db.Query).WhereLike":                 on(func(r *db.Query) any { return r.WhereLike("id", "a", false) }),
	"(*go.laravel.com/db.Query).WhereLt":                   on(func(r *db.Query) any { return r.WhereLt("id", 1) }),
	"(*go.laravel.com/db.Query).WhereMonth":                on(func(r *db.Query) any { return r.WhereMonth("id", "=", 0) }),
	"(*go.laravel.com/db.Query).WhereNe":                   on(func(r *db.Query) any { return r.WhereNe("id", 1) }),
	"(*go.laravel.com/db.Query).WhereNotDistinctFrom":      on(func(r *db.Query) any { return r.WhereNotDistinctFrom("id", 1) }),
	"(*go.laravel.com/db.Query).WhereNotExists":            on(func(r *db.Query) any { return r.WhereNotExists(db.Table("others")) }),
	"(*go.laravel.com/db.Query).WhereNotIn":                on(func(r *db.Query) any { return r.WhereNotIn("id", []int64{1}) }),
	"(*go.laravel.com/db.Query).WhereNotLike":              on(func(r *db.Query) any { return r.WhereNotLike("id", "a", false) }),
	"(*go.laravel.com/db.Query).WhereNotNull":              on(func(r *db.Query) any { return r.WhereNotNull("id") }),
	"(*go.laravel.com/db.Query).WhereNowOrFuture":          on(func(r *db.Query) any { return r.WhereNowOrFuture("id") }),
	"(*go.laravel.com/db.Query).WhereNowOrPast":            on(func(r *db.Query) any { return r.WhereNowOrPast("id") }),
	"(*go.laravel.com/db.Query).WhereNull":                 on(func(r *db.Query) any { return r.WhereNull("id") }),
	"(*go.laravel.com/db.Query).WherePast":                 on(func(r *db.Query) any { return r.WherePast("id") }),
	"(*go.laravel.com/db.Query).WhereRaw":                  on(func(r *db.Query) any { return r.WhereRaw("1 = 1") }),
	"(*go.laravel.com/db.Query).WhereSub":                  on(func(r *db.Query) any { return r.WhereSub(db.Table("others"), "=", 1) }),
	"(*go.laravel.com/db.Query).WhereTime":                 on(func(r *db.Query) any { return r.WhereTime("id", "=", "10:00:00") }),
	"(*go.laravel.com/db.Query).WhereToday":                on(func(r *db.Query) any { return r.WhereToday("id") }),
	"(*go.laravel.com/db.Query).WhereTodayOrAfter":         on(func(r *db.Query) any { return r.WhereTodayOrAfter("id") }),
	"(*go.laravel.com/db.Query).WhereTodayOrBefore":        on(func(r *db.Query) any { return r.WhereTodayOrBefore("id") }),
	"(*go.laravel.com/db.Query).WhereVectorSimilarTo":      on(func(r *db.Query) any { return r.WhereVectorSimilarTo("id", []float32{1}, 0) }),
	"(*go.laravel.com/db.Query).WhereYear":                 on(func(r *db.Query) any { return r.WhereYear("id", "=", 0) }),
	"(*go.laravel.com/db.Query).WithoutLimit":              on(func(r *db.Query) any { return r.WithoutLimit() }),
	"(*go.laravel.com/httpclient.Client).Accept":           on(func(r *httpclient.Client) any { return r.Accept("") }),
	"(*go.laravel.com/httpclient.Client).AcceptJSON":       on(func(r *httpclient.Client) any { return r.AcceptJSON() }),
	"(*go.laravel.com/httpclient.Client).AfterResponse":    on(func(r *httpclient.Client) any { return r.AfterResponse(nil) }),
	"(*go.laravel.com/httpclient.Client).Attach":           on(func(r *httpclient.Client) any { return r.Attach("", httpclient.Attachment{}) }),
	"(*go.laravel.com/httpclient.Client).BaseURL":          on(func(r *httpclient.Client) any { return r.BaseURL("") }),
	"(*go.laravel.com/httpclient.Client).BasicAuth":        on(func(r *httpclient.Client) any { return r.BasicAuth("", "") }),
	"(*go.laravel.com/httpclient.Client).BeforeSending":    on(func(r *httpclient.Client) any { return r.BeforeSending(nil) }),
	"(*go.laravel.com/httpclient.Client).Body":             on(func(r *httpclient.Client) any { return r.Body(nil, "") }),
	"(*go.laravel.com/httpclient.Client).BodyFile":         on(func(r *httpclient.Client) any { return r.BodyFile("", "") }),
	"(*go.laravel.com/httpclient.Client).CheckRedirect":    on(func(r *httpclient.Client) any { return r.CheckRedirect(nil) }),
	"(*go.laravel.com/httpclient.Client).ConnectTimeout":   on(func(r *httpclient.Client) any { return r.ConnectTimeout(0) }),
	"(*go.laravel.com/httpclient.Client).EnsureSuccessful": on(func(r *httpclient.Client) any { return r.EnsureSuccessful() }),
	"(*go.laravel.com/httpclient.Client).Form":             on(func(r *httpclient.Client) any { return r.Form(nil) }),
	"(*go.laravel.com/httpclient.Client).Header":           on(func(r *httpclient.Client) any { return r.Header("", "") }),
	"(*go.laravel.com/httpclient.Client).JSON":             on(func(r *httpclient.Client) any { return r.JSON(nil) }),
	"(*go.laravel.com/httpclient.Client).Query":            on(func(r *httpclient.Client) any { return r.Query(nil) }),
	"(*go.laravel.com/httpclient.Client).QueryParam":       on(func(r *httpclient.Client) any { return r.QueryParam("", "") }),
	"(*go.laravel.com/httpclient.Client).RedactURL":        on(func(r *httpclient.Client) any { return r.RedactURL() }),
	"(*go.laravel.com/httpclient.Client).Retry":            on(func(r *httpclient.Client) any { return r.Retry(1) }),
	"(*go.laravel.com/httpclient.Client).RetryWhen":        on(func(r *httpclient.Client) any { return r.RetryWhen(nil) }),
	"(*go.laravel.com/httpclient.Client).Timeout":          on(func(r *httpclient.Client) any { return r.Timeout(0) }),
	"(*go.laravel.com/httpclient.Client).Token":            on(func(r *httpclient.Client) any { return r.Token("") }),
	"(*go.laravel.com/httpclient.Client).TotalTimeout":     on(func(r *httpclient.Client) any { return r.TotalTimeout(0) }),
	"(*go.laravel.com/httpclient.Client).Transport":        on(func(r *httpclient.Client) any { return r.Transport(nil) }),
	"(*go.laravel.com/httpclient.Client).URLParameters":    on(func(r *httpclient.Client) any { return r.URLParameters() }),
	"(*go.laravel.com/httpclient.Client).UserAgent":        on(func(r *httpclient.Client) any { return r.UserAgent("") }),
	"(*go.laravel.com/mail.Mailer).BCC":                    on(func(r *mail.Mailer) any { return r.BCC() }),
	"(*go.laravel.com/mail.Mailer).CC":                     on(func(r *mail.Mailer) any { return r.CC() }),
	"(*go.laravel.com/mail.Mailer).Delay":                  on(func(r *mail.Mailer) any { return r.Delay(0) }),
	"(*go.laravel.com/mail.Mailer).Backoff":                on(func(r *mail.Mailer) any { return r.Backoff() }),
	"(*go.laravel.com/mail.Mailer).Tries":                  on(func(r *mail.Mailer) any { return r.Tries(1) }),
	"(*go.laravel.com/mail.Mailer).Locale":                 on(func(r *mail.Mailer) any { return r.Locale("") }),
	"(*go.laravel.com/mail.Mailer).OnConnection":           on(func(r *mail.Mailer) any { return r.OnConnection("") }),
	"(*go.laravel.com/mail.Mailer).OnQueue":                on(func(r *mail.Mailer) any { return r.OnQueue("") }),
	"(*go.laravel.com/mail.Mailer).To":                     on(func(r *mail.Mailer) any { return r.To() }),
	"(*go.laravel.com/mail.Mailer).Use":                    on(func(r *mail.Mailer) any { return r.Use("") }),
	"(*go.laravel.com/model.Builder[T]).CrossJoin":         on(func(r *model.Builder[gadget]) any { return r.CrossJoin("others") }),
	"(*go.laravel.com/model.Builder[T]).Distinct":          on(func(r *model.Builder[gadget]) any { return r.Distinct() }),
	"(*go.laravel.com/model.Builder[T]).ForPage":           on(func(r *model.Builder[gadget]) any { return r.ForPage(1, 1) }),
	"(*go.laravel.com/model.Builder[T]).GroupBy":           on(func(r *model.Builder[gadget]) any { return r.GroupBy("id") }),
	"(*go.laravel.com/model.Builder[T]).Having":            on(func(r *model.Builder[gadget]) any { return r.Having("id", "=", 1) }),
	"(*go.laravel.com/model.Builder[T]).HavingRaw":         on(func(r *model.Builder[gadget]) any { return r.HavingRaw("1 = 1") }),
	"(*go.laravel.com/model.Builder[T]).InOrderOf":         on(func(r *model.Builder[gadget]) any { return r.InOrderOf("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).InRandomOrder":     on(func(r *model.Builder[gadget]) any { return r.InRandomOrder() }),
	"(*go.laravel.com/model.Builder[T]).Join":              on(func(r *model.Builder[gadget]) any { return r.Join("others", "id", "=", "id") }),
	"(*go.laravel.com/model.Builder[T]).JoinOn": on(func(r *model.Builder[gadget]) any {
		return r.JoinOn("others", func(q *db.Query) *db.Query { return q.WhereColumn("id", "=", "id") })
	}),
	"(*go.laravel.com/model.Builder[T]).Latest":   on(func(r *model.Builder[gadget]) any { return r.Latest("id") }),
	"(*go.laravel.com/model.Builder[T]).LeftJoin": on(func(r *model.Builder[gadget]) any { return r.LeftJoin("others", "id", "=", "id") }),
	"(*go.laravel.com/model.Builder[T]).LeftJoinOn": on(func(r *model.Builder[gadget]) any {
		return r.LeftJoinOn("others", func(q *db.Query) *db.Query { return q.WhereColumn("id", "=", "id") })
	}),
	"(*go.laravel.com/model.Builder[T]).Limit":        on(func(r *model.Builder[gadget]) any { return r.Limit(1) }),
	"(*go.laravel.com/model.Builder[T]).LimitPer":     on(func(r *model.Builder[gadget]) any { return r.LimitPer("id") }),
	"(*go.laravel.com/model.Builder[T]).Offset":       on(func(r *model.Builder[gadget]) any { return r.Offset(1) }),
	"(*go.laravel.com/model.Builder[T]).Oldest":       on(func(r *model.Builder[gadget]) any { return r.Oldest("id") }),
	"(*go.laravel.com/model.Builder[T]).OrDoesntHave": on(func(r *model.Builder[gadget]) any { return r.OrDoesntHave("thing") }),
	"(*go.laravel.com/model.Builder[T]).OrDoesntHaveWhere": on(func(r *model.Builder[gadget]) any {
		return r.OrDoesntHaveWhere[thing]("thing", func(q *model.Builder[thing]) *model.Builder[thing] { return q })
	}),
	"(*go.laravel.com/model.Builder[T]).OrHas": on(func(r *model.Builder[gadget]) any { return r.OrHas("thing") }),
	"(*go.laravel.com/model.Builder[T]).OrHasWhere": on(func(r *model.Builder[gadget]) any {
		return r.OrHasWhere[thing]("thing", func(q *model.Builder[thing]) *model.Builder[thing] { return q })
	}),
	"(*go.laravel.com/model.Builder[T]).OrHaving":                    on(func(r *model.Builder[gadget]) any { return r.OrHaving("id", "=", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhere":                     on(func(r *model.Builder[gadget]) any { return r.OrWhere("id", "=", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereBelongsTo":            on(func(r *model.Builder[gadget]) any { return r.OrWhereBelongsTo(&thing{ID: 1}) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereDoesntHaveRelation":   on(func(r *model.Builder[gadget]) any { return r.OrWhereDoesntHaveRelation("thing", "id", "=", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereDoesntHaveRelationEq": on(func(r *model.Builder[gadget]) any { return r.OrWhereDoesntHaveRelationEq("thing", "id", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereEq":                   on(func(r *model.Builder[gadget]) any { return r.OrWhereEq("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereGe":                   on(func(r *model.Builder[gadget]) any { return r.OrWhereGe("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereGroup": on(func(r *model.Builder[gadget]) any {
		return r.OrWhereGroup(func(q *model.Builder[gadget]) *model.Builder[gadget] { return q.WhereEq("id", 1) })
	}),
	"(*go.laravel.com/model.Builder[T]).OrWhereGt":         on(func(r *model.Builder[gadget]) any { return r.OrWhereGt("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereLe":         on(func(r *model.Builder[gadget]) any { return r.OrWhereLe("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereLike":       on(func(r *model.Builder[gadget]) any { return r.OrWhereLike("id", "a", false) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereLt":         on(func(r *model.Builder[gadget]) any { return r.OrWhereLt("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereNe":         on(func(r *model.Builder[gadget]) any { return r.OrWhereNe("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereNotLike":    on(func(r *model.Builder[gadget]) any { return r.OrWhereNotLike("id", "a", false) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereRaw":        on(func(r *model.Builder[gadget]) any { return r.OrWhereRaw("1 = 1") }),
	"(*go.laravel.com/model.Builder[T]).OrWhereRelation":   on(func(r *model.Builder[gadget]) any { return r.OrWhereRelation("thing", "id", "=", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrWhereRelationEq": on(func(r *model.Builder[gadget]) any { return r.OrWhereRelationEq("thing", "id", 1) }),
	"(*go.laravel.com/model.Builder[T]).OrderBy":           on(func(r *model.Builder[gadget]) any { return r.OrderBy("id") }),
	"(*go.laravel.com/model.Builder[T]).OrderByDesc":       on(func(r *model.Builder[gadget]) any { return r.OrderByDesc("id") }),
	"(*go.laravel.com/model.Builder[T]).OrderByDirection":  on(func(r *model.Builder[gadget]) any { return r.OrderByDirection("id", 0) }),
	"(*go.laravel.com/model.Builder[T]).OrderByRaw":        on(func(r *model.Builder[gadget]) any { return r.OrderByRaw("1 = 1") }),
	"(*go.laravel.com/model.Builder[T]).OrderByRelevance": on(func(r *model.Builder[gadget]) any {
		return r.OrderByRelevance(db.FullText{Columns: []string{"name"}, Terms: "a"})
	}),
	"(*go.laravel.com/model.Builder[T]).OrderBySub":            on(func(r *model.Builder[gadget]) any { return r.OrderBySub(db.Table("others")) }),
	"(*go.laravel.com/model.Builder[T]).OrderBySubDesc":        on(func(r *model.Builder[gadget]) any { return r.OrderBySubDesc(db.Table("others")) }),
	"(*go.laravel.com/model.Builder[T]).OrderByVectorDistance": on(func(r *model.Builder[gadget]) any { return r.OrderByVectorDistance("id", []float32{1}) }),
	"(*go.laravel.com/model.Builder[T]).Reorder":               on(func(r *model.Builder[gadget]) any { return r.Reorder() }),
	"(*go.laravel.com/model.Builder[T]).RightJoin":             on(func(r *model.Builder[gadget]) any { return r.RightJoin("others", "id", "=", "id") }),
	"(*go.laravel.com/model.Builder[T]).RightJoinOn": on(func(r *model.Builder[gadget]) any {
		return r.RightJoinOn("others", func(q *db.Query) *db.Query { return q.WhereColumn("id", "=", "id") })
	}),
	"(*go.laravel.com/model.Builder[T]).Select":            on(func(r *model.Builder[gadget]) any { return r.Select("id") }),
	"(*go.laravel.com/model.Builder[T]).Where":             on(func(r *model.Builder[gadget]) any { return r.Where("id", "=", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereAfterToday":   on(func(r *model.Builder[gadget]) any { return r.WhereAfterToday("id") }),
	"(*go.laravel.com/model.Builder[T]).WhereBeforeToday":  on(func(r *model.Builder[gadget]) any { return r.WhereBeforeToday("id") }),
	"(*go.laravel.com/model.Builder[T]).WhereBelongsTo":    on(func(r *model.Builder[gadget]) any { return r.WhereBelongsTo(&thing{ID: 1}) }),
	"(*go.laravel.com/model.Builder[T]).WhereBetween":      on(func(r *model.Builder[gadget]) any { return r.WhereBetween("id", 1, 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereColumn":       on(func(r *model.Builder[gadget]) any { return r.WhereColumn("id", "=", "id") }),
	"(*go.laravel.com/model.Builder[T]).WhereContains":     on(func(r *model.Builder[gadget]) any { return r.WhereContains("id", "a") }),
	"(*go.laravel.com/model.Builder[T]).WhereContainsIf":   on(func(r *model.Builder[gadget]) any { return r.WhereContainsIf(true, "id", "a") }),
	"(*go.laravel.com/model.Builder[T]).WhereDate":         on(func(r *model.Builder[gadget]) any { return r.WhereDate("id", "=", "2026-01-02") }),
	"(*go.laravel.com/model.Builder[T]).WhereDay":          on(func(r *model.Builder[gadget]) any { return r.WhereDay("id", "=", 0) }),
	"(*go.laravel.com/model.Builder[T]).WhereDistinctFrom": on(func(r *model.Builder[gadget]) any { return r.WhereDistinctFrom("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereEq":           on(func(r *model.Builder[gadget]) any { return r.WhereEq("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereEqIf":         on(func(r *model.Builder[gadget]) any { return r.WhereEqIf(true, "id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereExists":       on(func(r *model.Builder[gadget]) any { return r.WhereExists(db.Table("others")) }),
	"(*go.laravel.com/model.Builder[T]).WhereFullText": on(func(r *model.Builder[gadget]) any {
		return r.WhereFullText(db.FullText{Columns: []string{"name"}, Terms: "a"})
	}),
	"(*go.laravel.com/model.Builder[T]).WhereFuture": on(func(r *model.Builder[gadget]) any { return r.WhereFuture("id") }),
	"(*go.laravel.com/model.Builder[T]).WhereGe":     on(func(r *model.Builder[gadget]) any { return r.WhereGe("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereGroup": on(func(r *model.Builder[gadget]) any {
		return r.WhereGroup(func(q *model.Builder[gadget]) *model.Builder[gadget] { return q.WhereEq("id", 1) })
	}),
	"(*go.laravel.com/model.Builder[T]).WhereGt":                   on(func(r *model.Builder[gadget]) any { return r.WhereGt("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereIn":                   on(func(r *model.Builder[gadget]) any { return r.WhereIn("id", []int64{1}) }),
	"(*go.laravel.com/model.Builder[T]).WhereJSONContains":         on(func(r *model.Builder[gadget]) any { return r.WhereJSONContains("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereJSONContainsKey":      on(func(r *model.Builder[gadget]) any { return r.WhereJSONContainsKey("name->a") }),
	"(*go.laravel.com/model.Builder[T]).WhereJSONDoesntContain":    on(func(r *model.Builder[gadget]) any { return r.WhereJSONDoesntContain("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereJSONDoesntContainKey": on(func(r *model.Builder[gadget]) any { return r.WhereJSONDoesntContainKey("name->a") }),
	"(*go.laravel.com/model.Builder[T]).WhereJSONLength":           on(func(r *model.Builder[gadget]) any { return r.WhereJSONLength("id", "=", 0) }),
	"(*go.laravel.com/model.Builder[T]).WhereLe":                   on(func(r *model.Builder[gadget]) any { return r.WhereLe("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereLike":                 on(func(r *model.Builder[gadget]) any { return r.WhereLike("id", "a", false) }),
	"(*go.laravel.com/model.Builder[T]).WhereLt":                   on(func(r *model.Builder[gadget]) any { return r.WhereLt("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereMonth":                on(func(r *model.Builder[gadget]) any { return r.WhereMonth("id", "=", 0) }),
	"(*go.laravel.com/model.Builder[T]).WhereNe":                   on(func(r *model.Builder[gadget]) any { return r.WhereNe("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereNotDistinctFrom":      on(func(r *model.Builder[gadget]) any { return r.WhereNotDistinctFrom("id", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereNotExists":            on(func(r *model.Builder[gadget]) any { return r.WhereNotExists(db.Table("others")) }),
	"(*go.laravel.com/model.Builder[T]).WhereNotIn":                on(func(r *model.Builder[gadget]) any { return r.WhereNotIn("id", []int64{1}) }),
	"(*go.laravel.com/model.Builder[T]).WhereNotLike":              on(func(r *model.Builder[gadget]) any { return r.WhereNotLike("id", "a", false) }),
	"(*go.laravel.com/model.Builder[T]).WhereNotNull":              on(func(r *model.Builder[gadget]) any { return r.WhereNotNull("id") }),
	"(*go.laravel.com/model.Builder[T]).WhereNowOrFuture":          on(func(r *model.Builder[gadget]) any { return r.WhereNowOrFuture("id") }),
	"(*go.laravel.com/model.Builder[T]).WhereNowOrPast":            on(func(r *model.Builder[gadget]) any { return r.WhereNowOrPast("id") }),
	"(*go.laravel.com/model.Builder[T]).WhereNull":                 on(func(r *model.Builder[gadget]) any { return r.WhereNull("id") }),
	"(*go.laravel.com/model.Builder[T]).WherePast":                 on(func(r *model.Builder[gadget]) any { return r.WherePast("id") }),
	"(*go.laravel.com/model.Builder[T]).WhereRaw":                  on(func(r *model.Builder[gadget]) any { return r.WhereRaw("1 = 1") }),
	"(*go.laravel.com/model.Builder[T]).WhereSub":                  on(func(r *model.Builder[gadget]) any { return r.WhereSub(db.Table("others"), "=", 1) }),
	"(*go.laravel.com/model.Builder[T]).WhereTime":                 on(func(r *model.Builder[gadget]) any { return r.WhereTime("id", "=", "10:00:00") }),
	"(*go.laravel.com/model.Builder[T]).WhereToday":                on(func(r *model.Builder[gadget]) any { return r.WhereToday("id") }),
	"(*go.laravel.com/model.Builder[T]).WhereTodayOrAfter":         on(func(r *model.Builder[gadget]) any { return r.WhereTodayOrAfter("id") }),
	"(*go.laravel.com/model.Builder[T]).WhereTodayOrBefore":        on(func(r *model.Builder[gadget]) any { return r.WhereTodayOrBefore("id") }),
	"(*go.laravel.com/model.Builder[T]).WhereVectorSimilarTo":      on(func(r *model.Builder[gadget]) any { return r.WhereVectorSimilarTo("id", []float32{1}, 0) }),
	"(*go.laravel.com/model.Builder[T]).WhereYear":                 on(func(r *model.Builder[gadget]) any { return r.WhereYear("id", "=", 0) }),
	"(*go.laravel.com/model.Builder[T]).With":                      on(func(r *model.Builder[gadget]) any { return r.With("thing") }),
	"(*go.laravel.com/model.Builder[T]).WithWhere": on(func(r *model.Builder[gadget]) any {
		return r.WithWhere[thing]("thing", func(q *model.Builder[thing]) *model.Builder[thing] { return q })
	}),
	"(*go.laravel.com/model.Builder[T]).WithoutLimit":         on(func(r *model.Builder[gadget]) any { return r.WithoutLimit() }),
	"(*go.laravel.com/notification.Notifier).Delay":           on(func(r *notification.Notifier) any { return r.Delay(0) }),
	"(*go.laravel.com/notification.Notifier).Locale":          on(func(r *notification.Notifier) any { return r.Locale("") }),
	"(*go.laravel.com/notification.Notifier).OnConnection":    on(func(r *notification.Notifier) any { return r.OnConnection("") }),
	"(*go.laravel.com/notification.Notifier).OnQueue":         on(func(r *notification.Notifier) any { return r.OnQueue("") }),
	"(*go.laravel.com/process.Runner).Dir":                    on(func(r *process.Runner) any { return r.Dir("") }),
	"(*go.laravel.com/process.Runner).EnsureSuccessful":       on(func(r *process.Runner) any { return r.EnsureSuccessful() }),
	"(*go.laravel.com/process.Runner).Env":                    on(func(r *process.Runner) any { return r.Env("", "") }),
	"(*go.laravel.com/process.Runner).IdleTimeout":            on(func(r *process.Runner) any { return r.IdleTimeout(0) }),
	"(*go.laravel.com/process.Runner).Input":                  on(func(r *process.Runner) any { return r.Input("") }),
	"(*go.laravel.com/process.Runner).Quietly":                on(func(r *process.Runner) any { return r.Quietly() }),
	"(*go.laravel.com/process.Runner).Stderr":                 on(func(r *process.Runner) any { return r.Stderr(nil) }),
	"(*go.laravel.com/process.Runner).Stdout":                 on(func(r *process.Runner) any { return r.Stdout(nil) }),
	"(*go.laravel.com/process.Runner).Timeout":                on(func(r *process.Runner) any { return r.Timeout(0) }),
	"(*go.laravel.com/process.Runner).UnsetEnv":               on(func(r *process.Runner) any { return r.UnsetEnv("") }),
	"(*go.laravel.com/process.Runner).WithoutInheritingEnv":   on(func(r *process.Runner) any { return r.WithoutInheritingEnv() }),
	"(*go.laravel.com/queue.Chain).Catch":                     on(func(r *queue.Chain) any { return r.Catch() }),
	"(*go.laravel.com/queue.Chain).Delay":                     on(func(r *queue.Chain) any { return r.Delay(0) }),
	"(*go.laravel.com/queue.Chain).DelayUntil":                on(func(r *queue.Chain) any { return r.DelayUntil(time.Time{}) }),
	"(*go.laravel.com/queue.Chain).OnConnection":              on(func(r *queue.Chain) any { return r.OnConnection("") }),
	"(*go.laravel.com/queue.Chain).OnQueue":                   on(func(r *queue.Chain) any { return r.OnQueue("") }),
	"(*go.laravel.com/queue.Chain).Then":                      on(func(r *queue.Chain) any { return r.Then() }),
	"(*go.laravel.com/queue.PendingBatch).AllowFailures":      on(func(r *queue.PendingBatch) any { return r.AllowFailures() }),
	"(*go.laravel.com/queue.PendingBatch).Catch":              on(func(r *queue.PendingBatch) any { return r.Catch() }),
	"(*go.laravel.com/queue.PendingBatch).Delay":              on(func(r *queue.PendingBatch) any { return r.Delay(0) }),
	"(*go.laravel.com/queue.PendingBatch).DelayUntil":         on(func(r *queue.PendingBatch) any { return r.DelayUntil(time.Time{}) }),
	"(*go.laravel.com/queue.PendingBatch).Finally":            on(func(r *queue.PendingBatch) any { return r.Finally() }),
	"(*go.laravel.com/queue.PendingBatch).Name":               on(func(r *queue.PendingBatch) any { return r.Name("") }),
	"(*go.laravel.com/queue.PendingBatch).OnConnection":       on(func(r *queue.PendingBatch) any { return r.OnConnection("") }),
	"(*go.laravel.com/queue.PendingBatch).OnQueue":            on(func(r *queue.PendingBatch) any { return r.OnQueue("") }),
	"(*go.laravel.com/queue.PendingBatch).Then":               on(func(r *queue.PendingBatch) any { return r.Then() }),
	"(*go.laravel.com/queue.PendingDispatch).Batch":           on(func(r *queue.PendingDispatch) any { return r.Batch() }),
	"(*go.laravel.com/queue.PendingDispatch).Chain":           on(func(r *queue.PendingDispatch) any { return r.Chain() }),
	"(*go.laravel.com/queue.PendingDispatch).DeduplicationID": on(func(r *queue.PendingDispatch) any { return r.DeduplicationID("") }),
	"(*go.laravel.com/queue.PendingDispatch).Delay":           on(func(r *queue.PendingDispatch) any { return r.Delay(0) }),
	"(*go.laravel.com/queue.PendingDispatch).DelayUntil":      on(func(r *queue.PendingDispatch) any { return r.DelayUntil(time.Time{}) }),
	"(*go.laravel.com/queue.PendingDispatch).OnConnection":    on(func(r *queue.PendingDispatch) any { return r.OnConnection("") }),
	"(*go.laravel.com/queue.PendingDispatch).OnGroup":         on(func(r *queue.PendingDispatch) any { return r.OnGroup("") }),
	"(*go.laravel.com/queue.PendingDispatch).OnQueue":         on(func(r *queue.PendingDispatch) any { return r.OnQueue("") }),
	"(*go.laravel.com/sms.Texter).Delay":                      on(func(r *sms.Texter) any { return r.Delay(0) }),
	"(*go.laravel.com/sms.Texter).From":                       on(func(r *sms.Texter) any { return r.From("") }),
	"(*go.laravel.com/sms.Texter).OnConnection":               on(func(r *sms.Texter) any { return r.OnConnection("") }),
	"(*go.laravel.com/sms.Texter).OnQueue":                    on(func(r *sms.Texter) any { return r.OnQueue("") }),
	"(*go.laravel.com/sms.Texter).To":                         on(func(r *sms.Texter) any { return r.To("") }),
	"(*go.laravel.com/sms.Texter).Use":                        on(func(r *sms.Texter) any { return r.Use("") }),
	"(*go.laravel.com/storage.Disk).Disk":                     on(func(r *storage.Disk) any { return r.Disk("") }),
	"(*go.laravel.com/storage.Disk).WithURLs":                 on(func(r *storage.Disk) any { return r.WithURLs(nil) }),
}

// ends has a call of each method that needs the application, with a context that
// has none.
func ends(ctx context.Context) map[string]func(any) any {
	return map[string]func(any) any{
		"(*go.laravel.com/broadcast.Broadcaster).Event":     on(func(r *broadcast.Broadcaster) any { r.Event(ctx, nil); return nil }),
		"(*go.laravel.com/broadcast.Broadcaster).Publish":   on(func(r *broadcast.Broadcaster) any { r.Publish(ctx, broadcast.Message{}); return nil }),
		"(*go.laravel.com/broadcast.Broadcaster).Send":      on(func(r *broadcast.Broadcaster) any { r.Send(ctx, broadcast.Channel{}, "", nil); return nil }),
		"(*go.laravel.com/broadcast.Broadcaster).SendNow":   on(func(r *broadcast.Broadcaster) any { r.SendNow(ctx, broadcast.Channel{}, "", nil); return nil }),
		"(*go.laravel.com/cache.AtomicLock).Acquire":        on(func(r *cache.AtomicLock) any { r.Acquire(ctx); return nil }),
		"(*go.laravel.com/cache.AtomicLock).Block":          on(func(r *cache.AtomicLock) any { r.Block(ctx, 0); return nil }),
		"(*go.laravel.com/cache.AtomicLock).BlockRun":       on(func(r *cache.AtomicLock) any { r.BlockRun(ctx, 0, nil); return nil }),
		"(*go.laravel.com/cache.AtomicLock).ForceRelease":   on(func(r *cache.AtomicLock) any { r.ForceRelease(ctx); return nil }),
		"(*go.laravel.com/cache.AtomicLock).IsLocked":       on(func(r *cache.AtomicLock) any { r.IsLocked(ctx); return nil }),
		"(*go.laravel.com/cache.AtomicLock).IsOwned":        on(func(r *cache.AtomicLock) any { r.IsOwned(ctx); return nil }),
		"(*go.laravel.com/cache.AtomicLock).Refresh":        on(func(r *cache.AtomicLock) any { r.Refresh(ctx); return nil }),
		"(*go.laravel.com/cache.AtomicLock).RefreshFor":     on(func(r *cache.AtomicLock) any { r.RefreshFor(ctx, time.Hour); return nil }),
		"(*go.laravel.com/cache.AtomicLock).Release":        on(func(r *cache.AtomicLock) any { r.Release(ctx); return nil }),
		"(*go.laravel.com/cache.AtomicLock).Run":            on(func(r *cache.AtomicLock) any { r.Run(ctx, nil); return nil }),
		"(*go.laravel.com/cache.Cache).Add":                 on(func(r *cache.Cache) any { r.Add(ctx, "", nil, 0); return nil }),
		"(*go.laravel.com/cache.Cache).CompareAndSwap":      on(func(r *cache.Cache) any { r.CompareAndSwap(ctx, "", nil, nil, 0); return nil }),
		"(*go.laravel.com/cache.Cache).Flexible":            on(func(r *cache.Cache) any { r.Flexible[thing](ctx, "", 0, 0, nil); return nil }),
		"(*go.laravel.com/cache.Cache).Flush":               on(func(r *cache.Cache) any { r.Flush(ctx); return nil }),
		"(*go.laravel.com/cache.Cache).ForceReleaseLock":    on(func(r *cache.Cache) any { r.ForceReleaseLock(ctx, ""); return nil }),
		"(*go.laravel.com/cache.Cache).Forget":              on(func(r *cache.Cache) any { r.Forget(ctx, ""); return nil }),
		"(*go.laravel.com/cache.Cache).Get":                 on(func(r *cache.Cache) any { r.Get[thing](ctx, ""); return nil }),
		"(*go.laravel.com/cache.Cache).Has":                 on(func(r *cache.Cache) any { r.Has(ctx, ""); return nil }),
		"(*go.laravel.com/cache.Cache).Increment":           on(func(r *cache.Cache) any { r.Increment(ctx, "", 0); return nil }),
		"(*go.laravel.com/cache.Cache).IncrementOrAdd":      on(func(r *cache.Cache) any { r.IncrementOrAdd(ctx, "", 0, 0); return nil }),
		"(*go.laravel.com/cache.Cache).Many":                on(func(r *cache.Cache) any { r.Many[thing](ctx); return nil }),
		"(*go.laravel.com/cache.Cache).Prune":               on(func(r *cache.Cache) any { r.Prune(ctx); return nil }),
		"(*go.laravel.com/cache.Cache).Pull":                on(func(r *cache.Cache) any { r.Pull[thing](ctx, ""); return nil }),
		"(*go.laravel.com/cache.Cache).Put":                 on(func(r *cache.Cache) any { r.Put(ctx, "", nil, 0); return nil }),
		"(*go.laravel.com/cache.Cache).PutMany":             on(func(r *cache.Cache) any { r.PutMany(ctx, nil, 0); return nil }),
		"(*go.laravel.com/cache.Cache).Remember":            on(func(r *cache.Cache) any { r.Remember[thing](ctx, "", 0, nil); return nil }),
		"(*go.laravel.com/cache.Cache).Resolve":             on(func(r *cache.Cache) any { r.Resolve(ctx); return nil }),
		"(*go.laravel.com/cache.Cache).Touch":               on(func(r *cache.Cache) any { r.Touch(ctx, "", 0); return nil }),
		"(*go.laravel.com/db.Query).Avg":                    on(func(r *db.Query) any { r.Avg[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/db.Query).Count":                  on(func(r *db.Query) any { r.Count(ctx); return nil }),
		"(*go.laravel.com/db.Query).CountDistinct":          on(func(r *db.Query) any { r.CountDistinct(ctx, "id"); return nil }),
		"(*go.laravel.com/db.Query).CursorPaginate":         on(func(r *db.Query) any { r.CursorPaginate[thing](ctx, pagination.Page{}); return nil }),
		"(*go.laravel.com/db.Query).CursorPaginateFunc":     on(func(r *db.Query) any { r.CursorPaginateFunc[thing](ctx, pagination.Page{}, nil); return nil }),
		"(*go.laravel.com/db.Query).Decrement":              on(func(r *db.Query) any { r.Decrement[int](ctx, "id", 1); return nil }),
		"(*go.laravel.com/db.Query).Delete":                 on(func(r *db.Query) any { r.Delete(ctx); return nil }),
		"(*go.laravel.com/db.Query).DeleteReturning":        on(func(r *db.Query) any { r.DeleteReturning[thing](ctx); return nil }),
		"(*go.laravel.com/db.Query).DeleteReturningInto":    on(func(r *db.Query) any { r.DeleteReturningInto(ctx, new(thing)); return nil }),
		"(*go.laravel.com/db.Query).Exists":                 on(func(r *db.Query) any { r.Exists(ctx); return nil }),
		"(*go.laravel.com/db.Query).Find":                   on(func(r *db.Query) any { r.Find[thing](ctx, 1); return nil }),
		"(*go.laravel.com/db.Query).FindInto":               on(func(r *db.Query) any { r.FindInto(ctx, new(thing), 1); return nil }),
		"(*go.laravel.com/db.Query).First":                  on(func(r *db.Query) any { r.First[thing](ctx); return nil }),
		"(*go.laravel.com/db.Query).FirstInto":              on(func(r *db.Query) any { r.FirstInto(ctx, new(thing)); return nil }),
		"(*go.laravel.com/db.Query).Get":                    on(func(r *db.Query) any { r.Get[thing](ctx); return nil }),
		"(*go.laravel.com/db.Query).GetInto":                on(func(r *db.Query) any { r.GetInto(ctx, new([]thing)); return nil }),
		"(*go.laravel.com/db.Query).Increment":              on(func(r *db.Query) any { r.Increment[int](ctx, "id", 1); return nil }),
		"(*go.laravel.com/db.Query).Insert":                 on(func(r *db.Query) any { r.Insert(ctx); return nil }),
		"(*go.laravel.com/db.Query).InsertGetID":            on(func(r *db.Query) any { r.InsertGetID(ctx, db.Values{"id": 1}); return nil }),
		"(*go.laravel.com/db.Query).InsertOrIgnore":         on(func(r *db.Query) any { r.InsertOrIgnore(ctx); return nil }),
		"(*go.laravel.com/db.Query).InsertReturning":        on(func(r *db.Query) any { r.InsertReturning[thing](ctx); return nil }),
		"(*go.laravel.com/db.Query).InsertReturningInto":    on(func(r *db.Query) any { r.InsertReturningInto(ctx, new(thing)); return nil }),
		"(*go.laravel.com/db.Query).InsertUsing":            on(func(r *db.Query) any { r.InsertUsing(ctx, nil, db.Table("others")); return nil }),
		"(*go.laravel.com/db.Query).Max":                    on(func(r *db.Query) any { r.Max[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/db.Query).Min":                    on(func(r *db.Query) any { r.Min[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/db.Query).Paginate":               on(func(r *db.Query) any { r.Paginate[thing](ctx, pagination.Page{}); return nil }),
		"(*go.laravel.com/db.Query).PaginateFunc":           on(func(r *db.Query) any { r.PaginateFunc[thing](ctx, pagination.Page{}, nil); return nil }),
		"(*go.laravel.com/db.Query).Pluck":                  on(func(r *db.Query) any { r.Pluck[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/db.Query).SimplePaginate":         on(func(r *db.Query) any { r.SimplePaginate[thing](ctx, pagination.Page{}); return nil }),
		"(*go.laravel.com/db.Query).Sole":                   on(func(r *db.Query) any { r.Sole[thing](ctx); return nil }),
		"(*go.laravel.com/db.Query).SoleInto":               on(func(r *db.Query) any { r.SoleInto(ctx, new(thing)); return nil }),
		"(*go.laravel.com/db.Query).Sum":                    on(func(r *db.Query) any { r.Sum[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/db.Query).ToSQL":                  on(func(r *db.Query) any { r.ToSQL(ctx); return nil }),
		"(*go.laravel.com/db.Query).Truncate":               on(func(r *db.Query) any { r.Truncate(ctx); return nil }),
		"(*go.laravel.com/db.Query).Update":                 on(func(r *db.Query) any { r.Update(ctx, db.Values{"id": 1}); return nil }),
		"(*go.laravel.com/db.Query).UpdateFrom":             on(func(r *db.Query) any { r.UpdateFrom(ctx, "others", nil, db.Values{"id": 1}); return nil }),
		"(*go.laravel.com/db.Query).UpdateReturning":        on(func(r *db.Query) any { r.UpdateReturning[thing](ctx, db.Values{"id": 1}); return nil }),
		"(*go.laravel.com/db.Query).UpdateReturningInto":    on(func(r *db.Query) any { r.UpdateReturningInto(ctx, new(thing), db.Values{"id": 1}); return nil }),
		"(*go.laravel.com/db.Query).UpsertSet":              on(func(r *db.Query) any { r.UpsertSet(ctx, nil, nil, nil); return nil }),
		"(*go.laravel.com/db.Query).Value":                  on(func(r *db.Query) any { r.Value[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/httpclient.Client).Delete":        on(func(r *httpclient.Client) any { r.Delete(ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).DeleteJSON":    on(func(r *httpclient.Client) any { r.DeleteJSON[thing](ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).Get":           on(func(r *httpclient.Client) any { r.Get(ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).GetJSON":       on(func(r *httpclient.Client) any { r.GetJSON[thing](ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).Head":          on(func(r *httpclient.Client) any { r.Head(ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).Patch":         on(func(r *httpclient.Client) any { r.Patch(ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).PatchJSON":     on(func(r *httpclient.Client) any { r.PatchJSON[thing](ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).Post":          on(func(r *httpclient.Client) any { r.Post(ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).PostJSON":      on(func(r *httpclient.Client) any { r.PostJSON[thing](ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).Put":           on(func(r *httpclient.Client) any { r.Put(ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).PutJSON":       on(func(r *httpclient.Client) any { r.PutJSON[thing](ctx, ""); return nil }),
		"(*go.laravel.com/httpclient.Client).Send":          on(func(r *httpclient.Client) any { r.Send(ctx, "", ""); return nil }),
		"(*go.laravel.com/httpclient.Client).Stream":        on(func(r *httpclient.Client) any { r.Stream(ctx, "", ""); return nil }),
		"(*go.laravel.com/mail.Mailer).Queue":               on(func(r *mail.Mailer) any { r.Queue(ctx, nil); return nil }),
		"(*go.laravel.com/mail.Mailer).QueueEmail":          on(func(r *mail.Mailer) any { r.QueueEmail(ctx, nil); return nil }),
		"(*go.laravel.com/mail.Mailer).Render":              on(func(r *mail.Mailer) any { r.Render(ctx, nil); return nil }),
		"(*go.laravel.com/mail.Mailer).Send":                on(func(r *mail.Mailer) any { r.Send(ctx, nil); return nil }),
		"(*go.laravel.com/mail.Mailer).SendEmail":           on(func(r *mail.Mailer) any { r.SendEmail(ctx, nil); return nil }),
		"(*go.laravel.com/model.Builder[T]).Avg":            on(func(r *model.Builder[gadget]) any { r.Avg[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/model.Builder[T]).Count":          on(func(r *model.Builder[gadget]) any { r.Count(ctx); return nil }),
		"(*go.laravel.com/model.Builder[T]).CountDistinct":  on(func(r *model.Builder[gadget]) any { r.CountDistinct(ctx, "id"); return nil }),
		"(*go.laravel.com/model.Builder[T]).CursorPaginate": on(func(r *model.Builder[gadget]) any { r.CursorPaginate(ctx, pagination.Page{}); return nil }),
		"(*go.laravel.com/model.Builder[T]).Decrement":      on(func(r *model.Builder[gadget]) any { r.Decrement(ctx, "id", 1); return nil }),
		"(*go.laravel.com/model.Builder[T]).Delete":         on(func(r *model.Builder[gadget]) any { r.Delete(ctx); return nil }),
		"(*go.laravel.com/model.Builder[T]).Exists":         on(func(r *model.Builder[gadget]) any { r.Exists(ctx); return nil }),
		"(*go.laravel.com/model.Builder[T]).FindMany":       on(func(r *model.Builder[gadget]) any { r.FindMany(ctx, []int64{1}); return nil }),
		"(*go.laravel.com/model.Builder[T]).First":          on(func(r *model.Builder[gadget]) any { r.First(ctx); return nil }),
		"(*go.laravel.com/model.Builder[T]).Get":            on(func(r *model.Builder[gadget]) any { r.Get(ctx); return nil }),
		"(*go.laravel.com/model.Builder[T]).Increment":      on(func(r *model.Builder[gadget]) any { r.Increment(ctx, "id", 1); return nil }),
		"(*go.laravel.com/model.Builder[T]).Max":            on(func(r *model.Builder[gadget]) any { r.Max[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/model.Builder[T]).Min":            on(func(r *model.Builder[gadget]) any { r.Min[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/model.Builder[T]).Paginate":       on(func(r *model.Builder[gadget]) any { r.Paginate(ctx, pagination.Page{}); return nil }),
		"(*go.laravel.com/model.Builder[T]).Pluck":          on(func(r *model.Builder[gadget]) any { r.Pluck[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/model.Builder[T]).SimplePaginate": on(func(r *model.Builder[gadget]) any { r.SimplePaginate(ctx, pagination.Page{}); return nil }),
		"(*go.laravel.com/model.Builder[T]).Sole":           on(func(r *model.Builder[gadget]) any { r.Sole(ctx); return nil }),
		"(*go.laravel.com/model.Builder[T]).Sum":            on(func(r *model.Builder[gadget]) any { r.Sum[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/model.Builder[T]).ToSQL":          on(func(r *model.Builder[gadget]) any { r.ToSQL(ctx); return nil }),
		"(*go.laravel.com/model.Builder[T]).Value":          on(func(r *model.Builder[gadget]) any { r.Value[float64](ctx, "id"); return nil }),
		"(*go.laravel.com/notification.Notifier).Queue":     on(func(r *notification.Notifier) any { r.Queue[*holder](ctx, nil); return nil }),
		"(*go.laravel.com/notification.Notifier).QueueAll":  on(func(r *notification.Notifier) any { r.QueueAll[*holder](ctx, nil, nil); return nil }),
		"(*go.laravel.com/notification.Notifier).Send":      on(func(r *notification.Notifier) any { r.Send[*holder](ctx, nil); return nil }),
		"(*go.laravel.com/notification.Notifier).SendAll":   on(func(r *notification.Notifier) any { r.SendAll[*holder](ctx, nil, nil); return nil }),
		"(*go.laravel.com/process.Runner).Run":              on(func(r *process.Runner) any { r.Run(ctx, ""); return nil }),
		"(*go.laravel.com/process.Runner).Shell":            on(func(r *process.Runner) any { r.Shell(ctx, ""); return nil }),
		"(*go.laravel.com/process.Runner).Start":            on(func(r *process.Runner) any { r.Start(ctx, ""); return nil }),
		"(*go.laravel.com/process.Runner).StartShell":       on(func(r *process.Runner) any { r.StartShell(ctx, ""); return nil }),
		"(*go.laravel.com/queue.Chain).Dispatch":            on(func(r *queue.Chain) any { r.Dispatch(ctx); return nil }),
		"(*go.laravel.com/queue.PendingBatch).Dispatch":     on(func(r *queue.PendingBatch) any { r.Dispatch(ctx); return nil }),
		"(*go.laravel.com/sms.Texter).Queue":                on(func(r *sms.Texter) any { r.Queue(ctx, ""); return nil }),
		"(*go.laravel.com/sms.Texter).Send":                 on(func(r *sms.Texter) any { r.Send(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).AllDirectories":     on(func(r *storage.Disk) any { r.AllDirectories(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).AllFiles":           on(func(r *storage.Disk) any { r.AllFiles(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Copy":               on(func(r *storage.Disk) any { r.Copy(ctx, "", ""); return nil }),
		"(*go.laravel.com/storage.Disk).CopyToDisk":         on(func(r *storage.Disk) any { r.CopyToDisk(ctx, "", nil, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Delete":             on(func(r *storage.Disk) any { r.Delete(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).DeleteMany":         on(func(r *storage.Disk) any { r.DeleteMany(ctx, nil); return nil }),
		"(*go.laravel.com/storage.Disk).DeleteDirectory":    on(func(r *storage.Disk) any { r.DeleteDirectory(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Directories":        on(func(r *storage.Disk) any { r.Directories(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).DirectoryExists":    on(func(r *storage.Disk) any { r.DirectoryExists(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Exists":             on(func(r *storage.Disk) any { r.Exists(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Files":              on(func(r *storage.Disk) any { r.Files(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Get":                on(func(r *storage.Disk) any { r.Get(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).GetWithLimit":       on(func(r *storage.Disk) any { r.GetWithLimit(ctx, "", 0); return nil }),
		"(*go.laravel.com/storage.Disk).JSON":               on(func(r *storage.Disk) any { r.JSON[thing](ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).LastModified":       on(func(r *storage.Disk) any { r.LastModified(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).MakeDirectory":      on(func(r *storage.Disk) any { r.MakeDirectory(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).MimeType":           on(func(r *storage.Disk) any { r.MimeType(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Missing":            on(func(r *storage.Disk) any { r.Missing(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Move":               on(func(r *storage.Disk) any { r.Move(ctx, "", ""); return nil }),
		"(*go.laravel.com/storage.Disk).MoveToDisk":         on(func(r *storage.Disk) any { r.MoveToDisk(ctx, "", nil, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Path":               on(func(r *storage.Disk) any { r.Path(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Put":                on(func(r *storage.Disk) any { r.Put(ctx, "", nil); return nil }),
		"(*go.laravel.com/storage.Disk).ReadStream":         on(func(r *storage.Disk) any { r.ReadStream(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Size":               on(func(r *storage.Disk) any { r.Size(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).Stat":               on(func(r *storage.Disk) any { r.Stat(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).TemporaryURL":       on(func(r *storage.Disk) any { r.TemporaryURL(ctx, "", 0); return nil }),
		"(*go.laravel.com/storage.Disk).TemporaryUploadURL": on(func(r *storage.Disk) any { r.TemporaryUploadURL(ctx, "", 0); return nil }),
		"(*go.laravel.com/storage.Disk).URL":                on(func(r *storage.Disk) any { r.URL(ctx, ""); return nil }),
		"(*go.laravel.com/storage.Disk).WriteStream":        on(func(r *storage.Disk) any { r.WriteStream(ctx, "", nil); return nil }),
	}
}

// TestEachReceiverWithoutAnApplicationPanics holds the table of the receivers to
// the framework. Each function that makes one, and each method that gives
// another, is called, and then a method that needs the application. Each method
// that needs it is called on each receiver that it is listed for.
func TestEachReceiverWithoutAnApplicationPanics(t *testing.T) {
	_, words := needs(t)
	table := readReceivers(t)
	methods := ends(t.Context())
	called := map[string]bool{}
	panics := func(t *testing.T, receiver any, of, method string) {
		t.Helper()
		says, call := table.receivers[of]["Needs"][method], methods[method]
		if call == nil {
			t.Fatalf("no call of %s is here", method)
		}
		called[of], called[method] = true, true
		if got, want := panicOf(func() { call(receiver) }), says+words; got != want {
			t.Errorf("%s panics with %q, want %q", method, got, want)
		}
	}
	// first calls one method that needs the application on a receiver, or on what
	// it gives when it has none.
	first := func(t *testing.T, receiver any, of string) {
		t.Helper()
		for _, method := range slices.Sorted(maps.Keys(table.receivers[of]["Gives"])) {
			next := table.receivers[of]["Gives"][method]
			if len(table.receivers[of]["Needs"]) == 0 && len(table.receivers[next]["Needs"]) > 0 {
				receiver, of = steps[method](receiver), next
			}
		}
		panics(t, receiver, of, slices.Sorted(maps.Keys(table.receivers[of]["Needs"]))[0])
	}

	for _, made := range []map[string]string{table.starts, table.named} {
		for name, of := range made {
			t.Run(name, func(t *testing.T) {
				if makers[name] == nil {
					t.Fatal("no call of the function is here")
				}
				called[name] = true
				first(t, makers[name](), of)
			})
		}
	}
	for of, receiver := range table.receivers {
		for method := range receiver["Needs"] {
			t.Run(of+" "+method, func(t *testing.T) { panics(t, makers[of](), of, method) })
		}
		for method, next := range receiver["Gives"] {
			t.Run(of+" "+method, func(t *testing.T) {
				if steps[method] == nil {
					t.Fatal("no call of the method is here")
				}
				called[method] = true
				first(t, steps[method](makers[of]()), next)
			})
		}
	}
	for _, names := range [][]string{slices.Collect(maps.Keys(makers)), slices.Collect(maps.Keys(steps)), slices.Collect(maps.Keys(methods))} {
		for _, name := range names {
			if !called[name] {
				t.Errorf("the table has no %s", name)
			}
		}
	}
}

// TestEachReturnedFunctionPanics does so for the functions that return one.
func TestEachReturnedFunctionPanics(t *testing.T) {
	_, words := needs(t)
	calls := map[string]func(){
		"go.laravel.com.Once": func() {
			_, _ = laravel.Once(func(context.Context) (int, error) { return 0, nil })(t.Context())
		},
		"go.laravel.com.OnceFor": func() {
			_, _ = laravel.OnceFor(func(context.Context, string) (int, error) { return 0, nil })(t.Context(), "k")
		},
		"go.laravel.com/auth/social.UserInfo": func() {
			_, _ = social.UserInfo("https://id.example.com/userinfo")(t.Context(), social.Token{Access: "a"})
		},
	}
	returned := readReceivers(t).returned
	if !slices.Equal(slices.Sorted(maps.Keys(returned)), slices.Sorted(maps.Keys(calls))) {
		t.Errorf("the calls are of %v, and the table has %v", slices.Sorted(maps.Keys(calls)), returned)
	}
	for name, call := range calls {
		if got, want := panicOf(call), returned[name]+words; got != want {
			t.Errorf("the function that %s returns panics with %q, want %q", name, got, want)
		}
	}
}

// A receiverTable is internal/appcontext/table/unbound.go.
type receiverTable struct {
	starts, named, returned map[string]string
	receivers               map[string]map[string]map[string]string
}

// readReceivers reads the table of the receivers from the source of the analyzer.
func readReceivers(t *testing.T) receiverTable {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "../../internal/appcontext/table/unbound.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	text := func(e ast.Expr) string {
		s, err := strconv.Unquote(e.(*ast.BasicLit).Value)
		if err != nil {
			t.Fatal(err)
		}

		return s
	}
	names := func(e ast.Expr) map[string]string {
		out := map[string]string{}
		for _, elt := range e.(*ast.CompositeLit).Elts {
			out[text(elt.(*ast.KeyValueExpr).Key)] = text(elt.(*ast.KeyValueExpr).Value)
		}

		return out
	}
	values := map[string]ast.Expr{}
	ast.Inspect(f, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok {
			values[spec.Names[0].Name] = spec.Values[0]
		}

		return true
	})
	table := receiverTable{names(values["Starts"]), names(values["Named"]), names(values["Returned"]), map[string]map[string]map[string]string{}}
	for _, elt := range values["Unbound"].(*ast.CompositeLit).Elts {
		receiver := map[string]map[string]string{}
		for _, field := range elt.(*ast.KeyValueExpr).Value.(*ast.CompositeLit).Elts {
			receiver[field.(*ast.KeyValueExpr).Key.(*ast.Ident).Name] = names(field.(*ast.KeyValueExpr).Value)
		}
		table.receivers[text(elt.(*ast.KeyValueExpr).Key)] = receiver
	}

	return table
}
