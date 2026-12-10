# Events, broadcasting and notifications

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#4](https://github.com/mpyw/laravel-go-lint/issues/4).

## What it will check

- A notification that builds email for a notifiable with no `MailAddress` method
- A notification that builds `sms.Text` or `slack.Message` for a notifiable with no `SMSNumber` or `SlackRoute` method
- `Messages.Channels` that holds a type no channel sends
- `notification.Routes` that gives a built-in channel a route of the wrong type
- An optional method with the wrong signature or receiver, which the framework never calls

The issue lists every planned check, in order of value.
