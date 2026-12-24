package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"
	"go.laravel.com/sms"

	"example.com/app/event/channel"
	"example.com/app/event/ondemand"
	"example.com/app/event/ownchannel"
)

// A sending is a case of the packages of notifications: the function of a fixture
// that holds the case's wants, and the send that runs it.
type sending struct {
	place any
	send  func(ctx context.Context) error
}

func sendingOf[N any](place any, n notification.Notification[N], to N) sending {
	return sending{place, func(ctx context.Context) error { return notification.Send(ctx, n, to) }}
}

// notifying returns an application's context, whose notifier has the channels of
// laravel.New and those given. It builds and checks each message, and records it in
// place of sending it.
func notifying(t *testing.T, channels ...notification.Channel) context.Context {
	client := laraveltest.New(t, laravel.Options{
		Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler),
		NotificationChannels: channels,
	})
	notificationtest.New(client)

	return client.Context()
}

// TestANotificationThatCantBeDeliveredPanics sends each notification of the fixtures.
// One with wants must panic with the words of one of them, and one without must be
// sent. A notification with several wants panics with the first, so each want must be
// the panic of some case.
//
// The notifications of channel/unsure.go and ondemand.Unsure aren't here: the
// analyzer is silent on them, and the framework panics on some.
func TestANotificationThatCantBeDeliveredPanics(t *testing.T) {
	user, member := &channel.User{ID: 1}, &channel.Member{}
	sent := make(chan *sms.Text, 1)
	sent <- &sms.Text{Body: "Paid"}
	cases := []sending{
		sendingOf(channel.Paid.Messages, channel.Paid{}, user),
		sendingOf((*channel.Received).Messages, &channel.Received{}, user),
		sendingOf(channel.Texted.Messages, channel.Texted{Body: "Paid"}, user),
		sendingOf(channel.Posted.Messages, channel.Posted{}, user),
		sendingOf(channel.Everything.Messages, channel.Everything{}, user),
		sendingOf(channel.ToValue.Messages, channel.ToValue{}, channel.Owner{Email: "owner@example.com"}),
		sendingOf(channel.TeamPaid.Messages, channel.TeamPaid{}, &channel.Team{}),
		sendingOf(channel.TeamTexted.Messages, channel.TeamTexted{}, &channel.Team{}),
		sendingOf(channel.TeamPosted.Messages, channel.TeamPosted{}, &channel.Team{}),
		sendingOf(channel.ShopPaid.Messages, channel.ShopPaid{}, channel.Shop{}),
		sendingOf(channel.BossTexted.Messages, channel.BossTexted{}, channel.Boss{}),
		sendingOf(channel.CardTexted.Messages, channel.CardTexted{}, channel.Card{}),
		sendingOf(channel.LinkPaid.Messages, channel.LinkPaid{}, &url.URL{}),
		sendingOf(channel.AllPaid.Messages, channel.AllPaid{}, []channel.User{*user}),
		sendingOf(channel.PointerPaid.Messages, channel.PointerPaid{}, channel.UserPointer(user)),
		sendingOf(channel.ReachablePaid.Messages, channel.ReachablePaid{}, new(channel.Reachable)),
		sendingOf(channel.Chosen.Messages, channel.Chosen{Texts: true}, user),
		sendingOf(channel.Declared.Messages, channel.Declared{}, user),
		sendingOf(channel.Valued.Messages, channel.Valued{}, user),
		sendingOf(channel.Named.Messages, channel.Named{}, user),
		sendingOf(channel.Switched.Messages, channel.Switched{Email: true}, user),
		sendingOf(channel.Switched.Messages, channel.Switched{Slack: true}, user),
		sendingOf(channel.Switched.Messages, channel.Switched{}, user),
		sendingOf(channel.Pointed.Messages, channel.Pointed{}, member),
		sendingOf(channel.Held.Messages, channel.Held{}, member),
		sendingOf(channel.Sent.Messages, channel.Sent{Texts: sent}, member),
		sendingOf(channel.Copied.Messages, channel.Copied{}, member),
		sendingOf[any](channel.PointedPost.Messages, channel.PointedPost{}, member),
		sendingOf(channel.Missing.Messages, channel.Missing{}, notification.Routes{}),
		sendingOf(channel.Welcome.Messages, channel.Welcome{}, member),
		sendingOf(channel.StaffWelcome.Messages, channel.StaffWelcome{}, channel.Staff{Member: member}),
		sendingOf(channel.ToPointer.Messages, channel.ToPointer{}, &channel.Owner{Email: "owner@example.com"}),
		sendingOf(channel.OnDemand.Messages, channel.OnDemand{}, notification.Routes{}),
		sendingOf[channel.Reachable](channel.ToReachable.Messages, channel.ToReachable{}, member),
		sendingOf(channel.NoMail.Messages, channel.NoMail{}, user),
		sendingOf(channel.Replaced.Messages, channel.Replaced{}, user),
		sendingOf(channel.Restarted.Messages, channel.Restarted{}, user),
		sendingOf(channel.Spread.Messages, channel.Spread{}, user),
		sendingOf(channel.Refused.Messages, channel.Refused{}, user),
	}
	for _, routes := range ondemand.Routes {
		cases = append(cases, sendingOf(routes, channel.OnDemand{}, routes()))
	}
	own := []sending{
		sendingOf(ownchannel.Paged.Messages, ownchannel.Paged{}, &ownchannel.User{}),
		sendingOf(ownchannel.Posted.Messages, ownchannel.Posted{}, &ownchannel.User{}),
	}

	var all []*regexp.Regexp
	attested := map[string]bool{}
	run := func(ctx context.Context, cases []sending) {
		for _, c := range cases {
			file, line := placeOf(c.place)
			t.Run(fmt.Sprintf("%s:%d", file, line), func(t *testing.T) {
				var err error
				got, want := panicOf(func() { err = c.send(ctx) }), wantsAt(t, file, line)
				all = append(all, want...)
				p := matching(want, strings.TrimPrefix(got, "notification: "))
				switch {
				case len(want) == 0 && (got != "" || err != nil):
					t.Errorf("no analyzer reports the notification, but it panics with %q, or fails with %v", got, err)
				case len(want) > 0 && p == nil:
					t.Errorf("the notification panics with %q, which isn't what the analyzer says, %v", got, want)
				case p != nil:
					attested[p.String()] = true
				}
			})
		}
	}
	run(notifying(t), cases)
	run(notifying(t, ownchannel.Channel), own)
	for _, p := range all {
		if !attested[p.String()] {
			t.Errorf("no notification panics with %q: give it a case of its own", p)
		}
	}
}

// TestARouteIsReadForAMessageOfItsChannel shows when a route of the wrong type
// panics: for a notification with a message on its channel, and not for one without.
func TestARouteIsReadForAMessageOfItsChannel(t *testing.T) {
	ctx, routes := notifying(t), notification.Routes{"slack": "https://hooks.slack.com/services/T0/B0/XXXX"}
	if got := panicOf(func() { _ = notification.Send(ctx, channel.OnDemand{}, routes) }); got == "" {
		t.Error("a notification with a Slack message is sent")
	}
	if err := notification.Send(ctx, onlyMail{}, routes); err != nil {
		t.Errorf("a notification without a Slack message fails with %v", err)
	}
}

// onlyMail is a notification with only an email.
type onlyMail struct{}

func (onlyMail) Messages(context.Context, notification.Routes) (notification.Messages, error) {
	return notification.Messages{Mail: channel.Receipt{Number: "1"}}, nil
}
