//declscope:namespace table // these are the last part of what the generated tables say
package table

// Words are what the panic says after the name in Needs. The test of the table
// reads them in the framework's source too.
const Words = " needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()"

// Query is the name in the panic of a query, also of one that model.Query starts.
const Query = "a db.Table query"
