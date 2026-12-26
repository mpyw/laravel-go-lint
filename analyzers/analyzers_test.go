package analyzers_test

import (
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/analyzers"
)

// TestAllKeepsItsOrder pins the list, so that an analyzer can't drop out
// of the command and the plugin, or move, unnoticed.
func TestAllKeepsItsOrder(t *testing.T) {
	var names []string
	for _, a := range analyzers.All {
		names = append(names, a.Name)
	}
	want := []string{"modelrelation", "modelcolumn", "modeltag", "schedule", "validationform", "validationrule", "dbquery", "dbmigrate", "dbtransaction", "dbnotfound", "routetable", "builderresult", "routeurl", "middlewareexclusion", "webform", "inertiapage", "webresponse", "rawinput", "queuejob", "workflow", "authuser", "backgroundctx", "servicetype", "consoleprompt", "oncevalue", "sharedwrite", "consolemarkup", "appcontext", "notification", "jsontype", "event", "broadcastchannel", "storagepath", "numeric", "dateformat", "httpresult", "searchmodel", "searchquery", "consolecommand", "keyvalue", "middlewarestack", "authresult", "authlookup", "authsetup", "userpassword", "socialprovider", "cryptsetting", "cachelock", "redisclient", "queuedmessage", "slackaction", "mailbody", "durationunit", "modelwrite", "sessionvalue", "aiagent", "aischema", "translation", "faker"}
	if !slices.Equal(names, want) {
		t.Errorf("analyzers.All is %v, want %v", names, want)
	}
}
