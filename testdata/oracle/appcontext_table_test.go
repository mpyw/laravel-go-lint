package oracle_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/factory"
	"go.laravel.com/feature"
	"go.laravel.com/hash"
	"go.laravel.com/httpclient"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/pagination"
	"go.laravel.com/process"
	"go.laravel.com/queue"
	"go.laravel.com/queuetest"
	"go.laravel.com/rate"
	"go.laravel.com/redis"
	"go.laravel.com/schema"
	"go.laravel.com/search"
	"go.laravel.com/search/meilisearch"
	"go.laravel.com/session"
	"go.laravel.com/slack"
	"go.laravel.com/storage"
	"go.laravel.com/urls"
	"go.laravel.com/view"
	"go.laravel.com/vite"
	"go.laravel.com/workflow"

	"example.com/app/auth/guards/people"
)

// A holder is one that a feature is checked for, and that a notification is
// sent to.
type holder struct{}

func (*holder) FeatureScope() string { return "Holder|1" }

// A thing is a model.
type thing struct {
	ID    int64
	Name  string
	Votes int64
}

// A tokened is a user whose table has a remember token.
type tokened struct {
	people.User
	RememberToken string
}

// A commentable is an interface of the kind that a morph_to relationship has.
type commentable interface{ MorphName() string }

var (
	things    = factory.New(func(*factory.Faker) thing { return thing{Name: "n"} })
	global    = feature.Define("global", func(context.Context, feature.Global) (bool, error) { return true, nil })
	perHolder = feature.Define("holder", func(context.Context, *holder) (bool, error) { return true, nil })
)

// needyCalls has a call of each function in the table of appcontext, by its
// name there, with a context that has no application. The other arguments are
// zero where that is enough: they don't matter, but for the mistakes that the
// framework finds first, such as an empty key.
func needyCalls(t *testing.T, ctx context.Context) map[string]func() {
	finish := func(context.Context) error { return nil }
	engine := meilisearch.New(config.Meilisearch{})
	index := &search.Index{Name: "things"}

	return map[string]func(){
		"(*go.laravel.com/ai.AudioResponse).Store":                func() { new(ai.AudioResponse).Store(ctx, "") },
		"(*go.laravel.com/ai.AudioResponse).StoreAs":              func() { new(ai.AudioResponse).StoreAs(ctx, "", "") },
		"(*go.laravel.com/ai.PendingAudio).Run":                   func() { new(ai.PendingAudio).Run(ctx) },
		"(*go.laravel.com/ai.PendingEmbedding).Run":               func() { new(ai.PendingEmbedding).Run(ctx) },
		"(*go.laravel.com/ai.PendingEmbeddings).Run":              func() { new(ai.PendingEmbeddings).Run(ctx) },
		"(*go.laravel.com/ai.PendingImage).Run":                   func() { new(ai.PendingImage).Run(ctx) },
		"(*go.laravel.com/ai.PendingTranscription).Run":           func() { new(ai.PendingTranscription).Run(ctx) },
		"(*go.laravel.com/factory.Factory[M]).Create":             func() { things.Create(ctx) },
		"(*go.laravel.com/factory.Factory[M]).CreateMany":         func() { things.CreateMany(ctx, 0) },
		"(*go.laravel.com/queue.PendingDispatch).Bulk":            func() { new(queue.PendingDispatch).Bulk(ctx) },
		"(*go.laravel.com/queue.PendingDispatch).Dispatch":        func() { new(queue.PendingDispatch).Dispatch(ctx, nil) },
		"(*go.laravel.com/search.Builder[T]).First":               func() { search.Query[thing]("t").First(ctx) },
		"(*go.laravel.com/search.Builder[T]).Get":                 func() { search.Query[thing]("t").Get(ctx) },
		"(*go.laravel.com/search.Builder[T]).Keys":                func() { search.Query[thing]("t").Keys(ctx) },
		"(*go.laravel.com/search.Builder[T]).Paginate":            func() { search.Query[thing]("t").Paginate(ctx, pagination.Page{}) },
		"(*go.laravel.com/search.Builder[T]).Raw":                 func() { search.Query[thing]("t").Raw(ctx) },
		"(*go.laravel.com/search.Builder[T]).SimplePaginate":      func() { search.Query[thing]("t").SimplePaginate(ctx, pagination.Page{}) },
		"(*go.laravel.com/search/meilisearch.Engine).Delete":      func() { engine.Delete(ctx, index, nil) },
		"(*go.laravel.com/search/meilisearch.Engine).DeleteIndex": func() { engine.DeleteIndex(ctx, "") },
		"(*go.laravel.com/search/meilisearch.Engine).Flush":       func() { engine.Flush(ctx, index) },
		"(*go.laravel.com/search/meilisearch.Engine).SyncIndex":   func() { engine.SyncIndex(ctx, index) },
		"(*go.laravel.com/search/meilisearch.Engine).Upsert":      func() { engine.Upsert(ctx, index, nil) },
		"(*go.laravel.com/slack.Interaction).Delete":              func() { new(slack.Interaction).Delete(ctx) },
		"(*go.laravel.com/workflow.PendingStart).Start":           func() { new(workflow.PendingStart).Start(ctx, nil) },
		"(*go.laravel.com/workflow.PendingStart).StartOnce":       func() { new(workflow.PendingStart).StartOnce(ctx, "k", nil) },
		"(go.laravel.com/ai.ConversationStore).Delete":            func() { ai.Conversations().Delete(ctx, "") },
		"(go.laravel.com/ai.ConversationStore).Find":              func() { ai.Conversations().Find(ctx, "") },
		"(go.laravel.com/ai.ConversationStore).ListFor":           func() { ai.Conversations().ListFor(ctx, ai.Owner{}, 0) },
		"(go.laravel.com/ai.ConversationStore).Messages":          func() { ai.Conversations().Messages(ctx, "") },
		"(go.laravel.com/ai.ConversationStore).RecentMessages":    func() { ai.Conversations().RecentMessages(ctx, "", 0) },
		"(go.laravel.com/ai.GeneratedImage).Store":                func() { new(ai.GeneratedImage).Store(ctx, "") },
		"(go.laravel.com/ai.GeneratedImage).StoreAs":              func() { new(ai.GeneratedImage).StoreAs(ctx, "", "") },
		"(go.laravel.com/ai.Pending[T]).Run":                      func() { new(ai.Pending[string]).Run(ctx) },
		"(go.laravel.com/auth.ModelUsers[U]).Find":                func() { new(auth.ModelUsers[people.User]).Find(ctx, "1") },
		"(go.laravel.com/auth.ModelUsers[U]).FindByEmail":         func() { new(auth.ModelUsers[people.User]).FindByEmail(ctx, "") },
		"(go.laravel.com/auth.ModelUsers[U]).FindForLogin":        func() { new(auth.ModelUsers[people.User]).FindForLogin(ctx, "") },
		"(go.laravel.com/auth.ModelUsers[U]).UpdateRememberToken": func() { new(auth.ModelUsers[tokened]).UpdateRememberToken(ctx, new(tokened), "") },
		"(go.laravel.com/auth.ResetPasswordEmail).Build":          func() { new(auth.ResetPasswordEmail).Build(ctx) },
		"(go.laravel.com/auth.VerificationEmail).Build":           func() { new(auth.VerificationEmail).Build(ctx) },
		"(go.laravel.com/date.Date).CompactForHumans":             func() { new(date.Date).CompactForHumans(ctx) },
		"(go.laravel.com/date.Date).ForHumans":                    func() { new(date.Date).ForHumans(ctx) },
		"(go.laravel.com/feature.Everyone).Activate":              func() { feature.Everyone{}.Activate(ctx, perHolder) },
		"(go.laravel.com/feature.Everyone).ActivateWith":          func() { feature.Everyone{}.ActivateWith(ctx, perHolder, true) },
		"(go.laravel.com/feature.Everyone).Deactivate":            func() { feature.Everyone{}.Deactivate(ctx, perHolder) },
		"(go.laravel.com/feature.Everyone).Forget":                func() { feature.Everyone{}.Forget(ctx, perHolder) },
		"(go.laravel.com/feature.Scoped[S]).Activate":             func() { new(feature.Scoped[*holder]).Activate(ctx, perHolder) },
		"(go.laravel.com/feature.Scoped[S]).ActivateWith":         func() { new(feature.Scoped[*holder]).ActivateWith(ctx, perHolder, true) },
		"(go.laravel.com/feature.Scoped[S]).Active":               func() { new(feature.Scoped[*holder]).Active(ctx, perHolder) },
		"(go.laravel.com/feature.Scoped[S]).All":                  func() { new(feature.Scoped[*holder]).All(ctx) },
		"(go.laravel.com/feature.Scoped[S]).Deactivate":           func() { new(feature.Scoped[*holder]).Deactivate(ctx, perHolder) },
		"(go.laravel.com/feature.Scoped[S]).Forget":               func() { new(feature.Scoped[*holder]).Forget(ctx, perHolder) },
		"(go.laravel.com/feature.Scoped[S]).Set":                  func() { new(feature.Scoped[*holder]).Set(ctx, perHolder, nil) },
		"(go.laravel.com/feature.Scoped[S]).Value":                func() { new(feature.Scoped[*holder]).Value(ctx, perHolder) },
		"(go.laravel.com/feature.Scoped[S]).ValueOf":              func() { new(feature.Scoped[*holder]).ValueOf(ctx, perHolder) },
		"go.laravel.com.Background":                               func() { laravel.Background(ctx, nil) },
		"go.laravel.com.Call":                                     func() { _ = laravel.Call(ctx, nil, "about") },
		"go.laravel.com.OnFinish":                                 func() { laravel.OnFinish(ctx, finish) },
		"go.laravel.com.OnFinishFor":                              func() { laravel.OnFinishFor(ctx, "k", finish) },
		"go.laravel.com.Report":                                   func() { laravel.Report(ctx, nil) },
		"go.laravel.com.ServicesOf":                               func() { laravel.ServicesOf[string](ctx) },
		"go.laravel.com/ai.CreateTables":                          func() { ai.CreateTables(ctx) },
		"go.laravel.com/ai.From":                                  func() { ai.From(ctx) },
		"go.laravel.com/ai.OrderBySimilarity":                     func() { ai.OrderBySimilarity(ctx, nil, "", "") },
		"go.laravel.com/ai.PruneConversations":                    func() { ai.PruneConversations(ctx, 0) },
		"go.laravel.com/ai.SimilarTo":                             func() { ai.SimilarTo(ctx, nil, "", "", 0) },
		"go.laravel.com/auth.CreateToken":                         func() { auth.CreateToken(ctx, new(people.User), "") },
		"go.laravel.com/auth.CreateTokensTable":                   func() { auth.CreateTokensTable(ctx) },
		"go.laravel.com/auth.FindToken":                           func() { auth.FindToken(ctx, new(people.User), 1) },
		"go.laravel.com/auth.RevokeAllTokens":                     func() { auth.RevokeAllTokens(ctx, new(people.User)) },
		"go.laravel.com/auth.Tokens":                              func() { auth.Tokens(ctx, new(people.User)) },
		"go.laravel.com/broadcast.From":                           func() { broadcast.From(ctx) },
		"go.laravel.com/broadcast.Send":                           func() { broadcast.Send(ctx, broadcast.Channel{}, "", nil) },
		"go.laravel.com/broadcast.SendNow":                        func() { broadcast.SendNow(ctx, broadcast.Channel{}, "", nil) },
		"go.laravel.com/cache.Add":                                func() { cache.Add(ctx, "", nil, 0) },
		"go.laravel.com/cache.CompareAndSwap":                     func() { cache.CompareAndSwap(ctx, "", nil, nil, 0) },
		"go.laravel.com/cache.CreateTables":                       func() { cache.CreateTables(ctx) },
		"go.laravel.com/cache.Flexible":                           func() { cache.Flexible[string](ctx, "", 0, 0, nil) },
		"go.laravel.com/cache.Flush":                              func() { cache.Flush(ctx) },
		"go.laravel.com/cache.ForceReleaseLock":                   func() { cache.ForceReleaseLock(ctx, "") },
		"go.laravel.com/cache.Forget":                             func() { cache.Forget(ctx, "") },
		"go.laravel.com/cache.From":                               func() { cache.From(ctx) },
		"go.laravel.com/cache.Get":                                func() { cache.Get[string](ctx, "") },
		"go.laravel.com/cache.Has":                                func() { cache.Has(ctx, "") },
		"go.laravel.com/cache.Increment":                          func() { cache.Increment(ctx, "", 0) },
		"go.laravel.com/cache.IncrementOrAdd":                     func() { cache.IncrementOrAdd(ctx, "", 0, 0) },
		"go.laravel.com/cache.Many":                               func() { cache.Many[string](ctx) },
		"go.laravel.com/cache.Pull":                               func() { cache.Pull[string](ctx, "") },
		"go.laravel.com/cache.Put":                                func() { cache.Put(ctx, "", nil, 0) },
		"go.laravel.com/cache.PutMany":                            func() { cache.PutMany(ctx, nil, 0) },
		"go.laravel.com/cache.Remember":                           func() { cache.Remember[string](ctx, "", 0, nil) },
		"go.laravel.com/cache.Touch":                              func() { cache.Touch(ctx, "", 0) },
		"go.laravel.com/config.From":                              func() { config.From(ctx) },
		"go.laravel.com/crypt.Decrypt":                            func() { crypt.Decrypt[string](ctx, "") },
		"go.laravel.com/crypt.DecryptString":                      func() { crypt.DecryptString(ctx, "") },
		"go.laravel.com/crypt.Encrypt":                            func() { crypt.Encrypt(ctx, nil) },
		"go.laravel.com/crypt.EncryptString":                      func() { crypt.EncryptString(ctx, "") },
		"go.laravel.com/crypt.From":                               func() { crypt.From(ctx) },
		"go.laravel.com/date.CompactForHumans":                    func() { date.CompactForHumans(ctx, time.Time{}) },
		"go.laravel.com/date.ForHumans":                           func() { date.ForHumans(ctx, time.Time{}) },
		"go.laravel.com/date.IsFuture":                            func() { date.IsFuture(ctx, time.Time{}) },
		"go.laravel.com/date.IsPast":                              func() { date.IsPast(ctx, time.Time{}) },
		"go.laravel.com/date.IsToday":                             func() { date.IsToday(ctx, time.Time{}) },
		"go.laravel.com/date.IsTomorrow":                          func() { date.IsTomorrow(ctx, time.Time{}) },
		"go.laravel.com/date.IsYesterday":                         func() { date.IsYesterday(ctx, time.Time{}) },
		"go.laravel.com/date.Now":                                 func() { date.Now(ctx) },
		"go.laravel.com/date.Today":                               func() { date.Today(ctx) },
		"go.laravel.com/date.TodayIn":                             func() { date.TodayIn(ctx, nil) },
		"go.laravel.com/db.Connection":                            func() { db.Connection(ctx, "") },
		"go.laravel.com/db.Cursor":                                func() { db.Cursor[string](ctx, "") },
		"go.laravel.com/db.Exec":                                  func() { db.Exec(ctx, "") },
		"go.laravel.com/db.From":                                  func() { db.From(ctx) },
		"go.laravel.com/db.Select":                                func() { db.Select[string](ctx, "") },
		"go.laravel.com/db.SelectInto":                            func() { db.SelectInto(ctx, nil, "") },
		"go.laravel.com/db.SelectOne":                             func() { db.SelectOne[string](ctx, "") },
		"go.laravel.com/db.SelectOneInto":                         func() { db.SelectOneInto(ctx, nil, "") },
		"go.laravel.com/db.SelectSets":                            func() { db.SelectSets(ctx, nil, "") },
		"go.laravel.com/db.Transaction":                           func() { db.Transaction(ctx, nil) },
		"go.laravel.com/db.TransactionValue":                      func() { db.TransactionValue[string](ctx, nil) },
		"go.laravel.com/db.TransactionValueWithAttempts":          func() { db.TransactionValueWithAttempts[string](ctx, 0, nil) },
		"go.laravel.com/db.TransactionWithAttempts":               func() { db.TransactionWithAttempts(ctx, 0, nil) },
		"go.laravel.com/db.Unprepared":                            func() { db.Unprepared(ctx, "") },
		"go.laravel.com/db.Writer":                                func() { db.Writer(ctx) },
		"go.laravel.com/event.Dispatch":                           func() { event.Dispatch(ctx, nil) },
		"go.laravel.com/event.HasListeners":                       func() { event.HasListeners[thing](ctx) },
		"go.laravel.com/feature.Activate":                         func() { feature.Activate(ctx, global) },
		"go.laravel.com/feature.ActivateWith":                     func() { feature.ActivateWith(ctx, global, true) },
		"go.laravel.com/feature.Active":                           func() { feature.Active(ctx, global) },
		"go.laravel.com/feature.All":                              func() { feature.All(ctx) },
		"go.laravel.com/feature.CreateTable":                      func() { feature.CreateTable(ctx) },
		"go.laravel.com/feature.Deactivate":                       func() { feature.Deactivate(ctx, global) },
		"go.laravel.com/feature.Defined":                          func() { feature.Defined(ctx) },
		"go.laravel.com/feature.Fake":                             func() { feature.Fake(ctx, perHolder, true) },
		"go.laravel.com/feature.FakeUsing":                        func() { feature.FakeUsing(ctx, perHolder, nil) },
		"go.laravel.com/feature.Find":                             func() { feature.Find(ctx, "") },
		"go.laravel.com/feature.Forget":                           func() { feature.Forget(ctx, global) },
		"go.laravel.com/feature.Load":                             func() { feature.Load(ctx, perHolder) },
		"go.laravel.com/feature.Value":                            func() { feature.Value(ctx, global) },
		"go.laravel.com/hash.From":                                func() { hash.From(ctx) },
		"go.laravel.com/hash.Make":                                func() { hash.Make(ctx, "") },
		"go.laravel.com/hash.NeedsRehash":                         func() { hash.NeedsRehash(ctx, "") },
		"go.laravel.com/httpclient.Delete":                        func() { httpclient.Delete(ctx, "") },
		"go.laravel.com/httpclient.DeleteJSON":                    func() { httpclient.DeleteJSON[string](ctx, "") },
		"go.laravel.com/httpclient.Get":                           func() { httpclient.Get(ctx, "") },
		"go.laravel.com/httpclient.GetJSON":                       func() { httpclient.GetJSON[string](ctx, "") },
		"go.laravel.com/httpclient.Head":                          func() { httpclient.Head(ctx, "") },
		"go.laravel.com/httpclient.Patch":                         func() { httpclient.Patch(ctx, "") },
		"go.laravel.com/httpclient.PatchJSON":                     func() { httpclient.PatchJSON[string](ctx, "") },
		"go.laravel.com/httpclient.Post":                          func() { httpclient.Post(ctx, "") },
		"go.laravel.com/httpclient.PostJSON":                      func() { httpclient.PostJSON[string](ctx, "") },
		"go.laravel.com/httpclient.Put":                           func() { httpclient.Put(ctx, "") },
		"go.laravel.com/httpclient.PutJSON":                       func() { httpclient.PutJSON[string](ctx, "") },
		"go.laravel.com/httpclient.Send":                          func() { httpclient.Send(ctx, "", "") },
		"go.laravel.com/httpclient.Stream":                        func() { httpclient.Stream(ctx, "", "") },
		"go.laravel.com/lang.Choice":                              func() { lang.Choice(ctx, 1, "", "") },
		"go.laravel.com/lang.Get":                                 func() { lang.Get(ctx, "") },
		"go.laravel.com/lang.Locale":                              func() { lang.Locale(ctx) },
		"go.laravel.com/mail.Queue":                               func() { mail.Queue(ctx, nil) },
		"go.laravel.com/mail.Render":                              func() { mail.Render(ctx, nil) },
		"go.laravel.com/mail.Send":                                func() { mail.Send(ctx, nil) },
		"go.laravel.com/model.Decrement":                          func() { model.Decrement(ctx, &thing{ID: 1}, "votes", 1) },
		"go.laravel.com/model.FindMorph":                          func() { model.FindMorph[commentable](ctx, "", nil) },
		"go.laravel.com/model.FirstOrCreate":                      func() { model.FirstOrCreate[thing](ctx, db.Values{"name": "n"}, nil) },
		"go.laravel.com/model.Fresh":                              func() { model.Fresh(ctx, &thing{ID: 1}) },
		"go.laravel.com/model.Increment":                          func() { model.Increment(ctx, &thing{ID: 1}, "votes", 1) },
		"go.laravel.com/model.Refresh":                            func() { model.Refresh(ctx, &thing{ID: 1}) },
		"go.laravel.com/model.Save":                               func() { model.Save(ctx, &thing{ID: 1}) },
		"go.laravel.com/notification.Queue":                       func() { notification.Queue[*holder](ctx, nil) },
		"go.laravel.com/notification.QueueAll":                    func() { notification.QueueAll[*holder](ctx, nil, nil) },
		"go.laravel.com/notification.Send":                        func() { notification.Send[*holder](ctx, nil) },
		"go.laravel.com/notification.SendAll":                     func() { notification.SendAll[*holder](ctx, nil, nil) },
		"go.laravel.com/process.Run":                              func() { process.Run(ctx, "") },
		"go.laravel.com/process.Shell":                            func() { process.Shell(ctx, "") },
		"go.laravel.com/process.Start":                            func() { process.Start(ctx, "") },
		"go.laravel.com/process.StartShell":                       func() { process.StartShell(ctx, "") },
		"go.laravel.com/queue.Bulk":                               func() { queue.Bulk(ctx) },
		"go.laravel.com/queue.CancelBatch":                        func() { queue.CancelBatch(ctx, "") },
		"go.laravel.com/queue.Clear":                              func() { queue.Clear(ctx, "", "") },
		"go.laravel.com/queue.CreateTables":                       func() { queue.CreateTables(ctx) },
		"go.laravel.com/queue.Dispatch":                           func() { queue.Dispatch(ctx, nil) },
		"go.laravel.com/queue.DispatchSync":                       func() { queue.DispatchSync(ctx, nil) },
		"go.laravel.com/queue.FindBatch":                          func() { queue.FindBatch(ctx, "") },
		"go.laravel.com/queue.From":                               func() { queue.From(ctx) },
		"go.laravel.com/queue.PruneBatches":                       func() { queue.PruneBatches(ctx, time.Time{}, 0) },
		"go.laravel.com/queue.Retry":                              func() { queue.Retry(ctx, queue.FailedJob{}) },
		"go.laravel.com/queue.RetryBatch":                         func() { queue.RetryBatch(ctx, "") },
		"go.laravel.com/queuetest.Attempt":                        func() { queuetest.Attempt(t, ctx, nil) },
		"go.laravel.com/rate.Attempt":                             func() { rate.Attempt(ctx, "", rate.Limit{}) },
		"go.laravel.com/rate.Check":                               func() { rate.Check(ctx, "", rate.Limit{}) },
		"go.laravel.com/rate.Clear":                               func() { rate.Clear(ctx, "") },
		"go.laravel.com/rate.Hit":                                 func() { rate.Hit(ctx, "", rate.Limit{}) },
		"go.laravel.com/redis.Connection":                         func() { redis.Connection(ctx, "") },
		"go.laravel.com/redis.From":                               func() { redis.From(ctx) },
		"go.laravel.com/redis.Manager":                            func() { redis.Manager(ctx) },
		"go.laravel.com/schema.Alter":                             func() { schema.Alter(ctx, "", nil) },
		"go.laravel.com/schema.Columns":                           func() { schema.Columns(ctx, "") },
		"go.laravel.com/schema.Create":                            func() { schema.Create(ctx, "", nil) },
		"go.laravel.com/schema.Drop":                              func() { schema.Drop(ctx, "") },
		"go.laravel.com/schema.DropAllTables":                     func() { schema.DropAllTables(ctx) },
		"go.laravel.com/schema.DropIfExists":                      func() { schema.DropIfExists(ctx, "") },
		"go.laravel.com/schema.EnsureVectorExtension":             func() { schema.EnsureVectorExtension(ctx) },
		"go.laravel.com/schema.ForeignKeys":                       func() { schema.ForeignKeys(ctx, "") },
		"go.laravel.com/schema.HasColumn":                         func() { schema.HasColumn(ctx, "", "") },
		"go.laravel.com/schema.HasColumns":                        func() { schema.HasColumns(ctx, "") },
		"go.laravel.com/schema.HasIndex":                          func() { schema.HasIndex(ctx, "") },
		"go.laravel.com/schema.HasTable":                          func() { schema.HasTable(ctx, "") },
		"go.laravel.com/schema.HasUnique":                         func() { schema.HasUnique(ctx, "") },
		"go.laravel.com/schema.HasView":                           func() { schema.HasView(ctx, "") },
		"go.laravel.com/schema.Indexes":                           func() { schema.Indexes(ctx, "") },
		"go.laravel.com/schema.Rename":                            func() { schema.Rename(ctx, "", "") },
		"go.laravel.com/schema.Tables":                            func() { schema.Tables(ctx) },
		"go.laravel.com/schema.Types":                             func() { schema.Types(ctx) },
		"go.laravel.com/schema.Views":                             func() { schema.Views(ctx) },
		"go.laravel.com/schema.WithoutForeignKeyConstraints":      func() { schema.WithoutForeignKeyConstraints(ctx, nil) },
		"go.laravel.com/search.Sync":                              func() { search.Sync(ctx, nil) },
		"go.laravel.com/session.CreateTable":                      func() { session.CreateTable(ctx) },
		"go.laravel.com/slack.AuthorizeURL":                       func() { slack.AuthorizeURL(ctx, "") },
		"go.laravel.com/slack.Install":                            func() { slack.Install(ctx, "") },
		"go.laravel.com/storage.AllDirectories":                   func() { storage.AllDirectories(ctx, "") },
		"go.laravel.com/storage.AllFiles":                         func() { storage.AllFiles(ctx, "") },
		"go.laravel.com/storage.Build":                            func() { storage.Build(ctx, nil) },
		"go.laravel.com/storage.Copy":                             func() { storage.Copy(ctx, "", "") },
		"go.laravel.com/storage.CopyToDisk":                       func() { storage.CopyToDisk(ctx, "", nil, "") },
		"go.laravel.com/storage.Delete":                           func() { storage.Delete(ctx, "") },
		"go.laravel.com/storage.DeleteDirectory":                  func() { storage.DeleteDirectory(ctx, "") },
		"go.laravel.com/storage.DeleteMany":                       func() { storage.DeleteMany(ctx, nil) },
		"go.laravel.com/storage.Directories":                      func() { storage.Directories(ctx, "") },
		"go.laravel.com/storage.DirectoryExists":                  func() { storage.DirectoryExists(ctx, "") },
		"go.laravel.com/storage.Exists":                           func() { storage.Exists(ctx, "") },
		"go.laravel.com/storage.Files":                            func() { storage.Files(ctx, "") },
		"go.laravel.com/storage.From":                             func() { storage.From(ctx) },
		"go.laravel.com/storage.Get":                              func() { storage.Get(ctx, "") },
		"go.laravel.com/storage.GetWithLimit":                     func() { storage.GetWithLimit(ctx, "", 0) },
		"go.laravel.com/storage.JSON":                             func() { storage.JSON[string](ctx, "") },
		"go.laravel.com/storage.LastModified":                     func() { storage.LastModified(ctx, "") },
		"go.laravel.com/storage.MakeDirectory":                    func() { storage.MakeDirectory(ctx, "") },
		"go.laravel.com/storage.MimeType":                         func() { storage.MimeType(ctx, "") },
		"go.laravel.com/storage.Missing":                          func() { storage.Missing(ctx, "") },
		"go.laravel.com/storage.Move":                             func() { storage.Move(ctx, "", "") },
		"go.laravel.com/storage.MoveToDisk":                       func() { storage.MoveToDisk(ctx, "", nil, "") },
		"go.laravel.com/storage.Path":                             func() { storage.Path(ctx, "") },
		"go.laravel.com/storage.Put":                              func() { storage.Put(ctx, "", nil) },
		"go.laravel.com/storage.ReadStream":                       func() { storage.ReadStream(ctx, "") },
		"go.laravel.com/storage.Size":                             func() { storage.Size(ctx, "") },
		"go.laravel.com/storage.Stat":                             func() { storage.Stat(ctx, "") },
		"go.laravel.com/storage.TemporaryURL":                     func() { storage.TemporaryURL(ctx, "", 0) },
		"go.laravel.com/storage.TemporaryUploadURL":               func() { storage.TemporaryUploadURL(ctx, "", 0) },
		"go.laravel.com/storage.TemporaryUploadURLWithType":       func() { storage.TemporaryUploadURLWithType(ctx, "", 0, "") },
		"go.laravel.com/storage.URL":                              func() { storage.URL(ctx, "") },
		"go.laravel.com/storage.WriteStream":                      func() { storage.WriteStream(ctx, "", nil) },
		"go.laravel.com/urls.Has":                                 func() { urls.Has(ctx, "") },
		"go.laravel.com/urls.Route":                               func() { urls.Route(ctx, "") },
		"go.laravel.com/urls.SignedRoute":                         func() { urls.SignedRoute(ctx, "") },
		"go.laravel.com/urls.TemporarySignedRoute":                func() { urls.TemporarySignedRoute(ctx, "", 0) },
		"go.laravel.com/urls.TemporarySignedRouteUntil":           func() { urls.TemporarySignedRouteUntil(ctx, "", time.Time{}) },
		"go.laravel.com/urls.TemporarySignedURL":                  func() { urls.TemporarySignedURL(ctx, "", 0, nil) },
		"go.laravel.com/urls.TemporarySignedURLUntil":             func() { urls.TemporarySignedURLUntil(ctx, "", time.Time{}, nil) },
		"go.laravel.com/urls.To":                                  func() { urls.To(ctx, "") },
		"go.laravel.com/urls.Verify":                              func() { urls.Verify(ctx, nil) },
		"go.laravel.com/view.Exists":                              func() { view.Exists(ctx, "") },
		"go.laravel.com/view.Render":                              func() { view.Render(ctx, "", nil) },
		"go.laravel.com/view.VendorAsset":                         func() { view.VendorAsset(ctx, "", "") },
		"go.laravel.com/vite.From":                                func() { vite.From(ctx) },
		"go.laravel.com/workflow.Cancel":                          func() { workflow.Cancel(ctx, "", "") },
		"go.laravel.com/workflow.CreateTables":                    func() { workflow.CreateTables(ctx) },
		"go.laravel.com/workflow.Find":                            func() { workflow.Find(ctx, "") },
		"go.laravel.com/workflow.From":                            func() { workflow.From(ctx) },
		"go.laravel.com/workflow.Resume":                          func() { workflow.Resume[string](ctx, "", "T") },
		"go.laravel.com/workflow.Retry":                           func() { workflow.Retry(ctx, "") },
		"go.laravel.com/workflow.Runs":                            func() { workflow.Runs(ctx, workflow.Filter{}) },
		"go.laravel.com/workflow.Start":                           func() { workflow.Start(ctx, nil) },
		"go.laravel.com/workflow.StartOnce":                       func() { workflow.StartOnce(ctx, "k", nil) },
		"go.laravel.com/workflow.WaitingFor":                      func() { workflow.WaitingFor(ctx, "t") },
	}
}

// TestEachFunctionOfTheTablePanics holds each entry of the table to the
// framework: the call must panic, with the name that the table has.
func TestEachFunctionOfTheTablePanics(t *testing.T) {
	table, words := needs(t)
	calls := needyCalls(t, t.Context())
	for name, says := range table {
		t.Run(name, func(t *testing.T) {
			call := calls[name]
			if call == nil {
				t.Fatal("no call of the function is here")
			}
			if got, want := panicOf(call), says+words; got != want {
				t.Errorf("the call panics with %q, want %q", got, want)
			}
		})
	}
	for name := range calls {
		if _, ok := table[name]; !ok {
			t.Errorf("the table has no %s", name)
		}
	}
}

// needs reads the table and its words from the source of the analyzer, which is
// internal to its module.
func needs(t *testing.T) (table map[string]string, words string) {
	t.Helper()
	table = map[string]string{}
	text := func(e ast.Expr) string {
		s, err := strconv.Unquote(e.(*ast.BasicLit).Value)
		if err != nil {
			t.Fatal(err)
		}

		return s
	}
	for _, file := range []string{"table.go", "words.go"} {
		f, err := parser.ParseFile(token.NewFileSet(), "../../internal/appcontext/table/"+file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.KeyValueExpr:
				table[text(n.Key)] = text(n.Value)
			case *ast.ValueSpec:
				if n.Names[0].Name == "Words" {
					words = text(n.Values[0])
				}
			}

			return true
		})
	}

	return table, words
}
