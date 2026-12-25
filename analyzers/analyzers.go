// Package analyzers lists every analyzer of laravel-go-lint, for the
// command and the golangci-lint plugin.
package analyzers

import (
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/appcontext"
	"github.com/mpyw/laravel-go-lint/authlookup"
	"github.com/mpyw/laravel-go-lint/authresult"
	"github.com/mpyw/laravel-go-lint/authuser"
	"github.com/mpyw/laravel-go-lint/backgroundctx"
	"github.com/mpyw/laravel-go-lint/broadcastchannel"
	"github.com/mpyw/laravel-go-lint/builderresult"
	"github.com/mpyw/laravel-go-lint/cachelock"
	"github.com/mpyw/laravel-go-lint/consolecommand"
	"github.com/mpyw/laravel-go-lint/consolemarkup"
	"github.com/mpyw/laravel-go-lint/consoleprompt"
	"github.com/mpyw/laravel-go-lint/dbmigrate"
	"github.com/mpyw/laravel-go-lint/dbquery"
	"github.com/mpyw/laravel-go-lint/dbtransaction"
	"github.com/mpyw/laravel-go-lint/durationunit"
	"github.com/mpyw/laravel-go-lint/event"
	"github.com/mpyw/laravel-go-lint/inertiapage"
	"github.com/mpyw/laravel-go-lint/jsontype"
	"github.com/mpyw/laravel-go-lint/keyvalue"
	"github.com/mpyw/laravel-go-lint/mailbody"
	"github.com/mpyw/laravel-go-lint/middlewareexclusion"
	"github.com/mpyw/laravel-go-lint/modelcolumn"
	"github.com/mpyw/laravel-go-lint/modelrelation"
	"github.com/mpyw/laravel-go-lint/modeltag"
	"github.com/mpyw/laravel-go-lint/modelwrite"
	"github.com/mpyw/laravel-go-lint/notification"
	"github.com/mpyw/laravel-go-lint/numeric"
	"github.com/mpyw/laravel-go-lint/oncevalue"
	"github.com/mpyw/laravel-go-lint/queuedmessage"
	"github.com/mpyw/laravel-go-lint/queuejob"
	"github.com/mpyw/laravel-go-lint/redisclient"
	"github.com/mpyw/laravel-go-lint/routetable"
	"github.com/mpyw/laravel-go-lint/routeurl"
	"github.com/mpyw/laravel-go-lint/schedule"
	"github.com/mpyw/laravel-go-lint/searchmodel"
	"github.com/mpyw/laravel-go-lint/searchquery"
	"github.com/mpyw/laravel-go-lint/servicetype"
	"github.com/mpyw/laravel-go-lint/sessionvalue"
	"github.com/mpyw/laravel-go-lint/sharedwrite"
	"github.com/mpyw/laravel-go-lint/slackaction"
	"github.com/mpyw/laravel-go-lint/storagepath"
	"github.com/mpyw/laravel-go-lint/validationform"
	"github.com/mpyw/laravel-go-lint/validationrule"
	"github.com/mpyw/laravel-go-lint/webform"
	"github.com/mpyw/laravel-go-lint/webresponse"
	"github.com/mpyw/laravel-go-lint/workflow"
)

// All is every analyzer, grouped by area. The order is stable: add a new
// area's analyzers after the last area's.
var All = []*analysis.Analyzer{
	modelrelation.Analyzer,
	modelcolumn.Analyzer,
	modeltag.Analyzer,
	schedule.Analyzer,
	validationform.Analyzer,
	validationrule.Analyzer,
	dbquery.Analyzer,
	dbmigrate.Analyzer,
	dbtransaction.Analyzer,
	routetable.Analyzer,
	builderresult.Analyzer,
	routeurl.Analyzer,
	middlewareexclusion.Analyzer,
	webform.Analyzer,
	inertiapage.Analyzer,
	webresponse.Analyzer,
	queuejob.Analyzer,
	workflow.Analyzer,
	authuser.Analyzer,
	backgroundctx.Analyzer,
	servicetype.Analyzer,
	consoleprompt.Analyzer,
	oncevalue.Analyzer,
	sharedwrite.Analyzer,
	consolemarkup.Analyzer,
	appcontext.Analyzer,
	notification.Analyzer,
	jsontype.Analyzer,
	event.Analyzer,
	broadcastchannel.Analyzer,
	storagepath.Analyzer,
	numeric.Analyzer,
	searchmodel.Analyzer,
	searchquery.Analyzer,
	consolecommand.Analyzer,
	keyvalue.Analyzer,
	authresult.Analyzer,
	authlookup.Analyzer,
	cachelock.Analyzer,
	redisclient.Analyzer,
	queuedmessage.Analyzer,
	slackaction.Analyzer,
	mailbody.Analyzer,
	durationunit.Analyzer,
	modelwrite.Analyzer,
	sessionvalue.Analyzer,
}
