// Package pattern holds the cases of the patterns of broadcast channels.
package pattern

import (
	"go.laravel.com/broadcast"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// A User is who subscribes.
type User struct{ ID int64 }

const (
	prefix = "orders."
	fifty  = "0123456789" + "0123456789" + "0123456789" + "0123456789" + "0123456789"
	// longest has as many bytes as a name may have.
	longest = fifty + fifty + fifty + fifty
)

func allow(*web.Request) (bool, error) { return true, nil }

func allowUser(*web.Request, *User) (bool, error) { return true, nil }

func join(*web.Request) (*broadcast.Member, error) { return nil, nil }

func joinUser(*web.Request, *User) (*broadcast.Member, error) { return nil, nil }

// Patterns each authorize a channel. A panic stops the boot.
var Patterns = []func(channel *routing.Channels){
	func(channel *routing.Channels) {
		channel.Private("orders/{order}", allowUser) // want `the broadcast channel orders/\{order\} isn't a channel name with \{parameters\}(?<hint> \(name it orders\.\{order\} here, in the event, and in the browser\))$`
	},
	func(channel *routing.Channels) {
		channel.Private[User]("orders.{order:slug}", allowUser) // want `the broadcast channel orders\.\{order:slug\} has an invalid or repeated parameter \{order:slug\}(?<hint> \(write \{order\}, and find it by slug in the callback\))$`
	},
	func(channel *routing.Channels) {
		channel.Presence("teams.{id}.{id}", joinUser) // want `the broadcast channel teams\.\{id\}\.\{id\} has an invalid or repeated parameter \{id\}`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("", allow) // want `the broadcast channel  isn't a channel name with \{parameters\}`
	},
	func(channel *routing.Channels) {
		channel.PresenceRequest("teams..{team}", join) // want `the broadcast channel teams\.\.\{team\} isn't a channel name with \{parameters\}`
	},
	func(channel *routing.Channels) {
		(*routing.Channels).PrivateRequest(channel, prefix+"{order", allow) // want `the broadcast channel orders\.\{order has an invalid or repeated parameter \{order`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{1st}", allow) // want `the broadcast channel orders\.\{1st\} has an invalid or repeated parameter \{1st\}`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.no-{order}", allow) // want `the broadcast channel orders\.no-\{order\} isn't a channel name with \{parameters\}(?<hint> \(give each \{parameter\} a part of its own, between dots\))$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("{order?}.a b", allow) // want `the broadcast channel \{order\?\}\.a b has an invalid or repeated parameter \{order\?\}`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("0"+longest, allow) // want `the broadcast channel 00123456789[0-9]* isn't a channel name with \{parameters\}`
	},
	func(channel *routing.Channels) {
		(*routing.Channels).Private[User](channel, "users/{user}", allowUser) // want `the broadcast channel users/\{user\} isn't a channel name with \{parameters\}(?<hint> \(name it users\.\{user\} here, in the event, and in the browser\))$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("/teams/{team}/rooms/{room}", allow) // want `the broadcast channel /teams/\{team\}/rooms/\{room\} isn't a channel name with \{parameters\}(?<hint> \(name it teams\.\{team\}\.rooms\.\{room\} here, in the event, and in the browser\))$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("teams/{id}/rooms/{id}", allow) // want `the broadcast channel teams/\{id\}/rooms/\{id\} isn't a channel name with \{parameters\}(?<hint> \(give each \{parameter\} a part of its own, between dots\))$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("{order}/lines", allow) // want `the broadcast channel \{order\}/lines has an invalid or repeated parameter \{order\}/lines(?<hint> \(name it \{order\}\.lines here, in the event, and in the browser\))$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders/a b", allow) // want `the broadcast channel orders/a b isn't a channel name with \{parameters\}$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{order}-lines", allow) // want `the broadcast channel orders\.\{order\}-lines has an invalid or repeated parameter \{order\}-lines(?<hint> \(give each \{parameter\} a part of its own, between dots\))$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{order}{line}", allow) // want `the broadcast channel orders\.\{order\}\{line\} has an invalid or repeated parameter \{order\}\{line\}(?<hint> \(give each \{parameter\} a part of its own, between dots\))$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("{order}.{order:slug}", allow) // want `the broadcast channel \{order\}\.\{order:slug\} has an invalid or repeated parameter \{order:slug\}$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{order:}", allow) // want `the broadcast channel orders\.\{order:\} has an invalid or repeated parameter \{order:\}$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{order:slug", allow) // want `the broadcast channel orders\.\{order:slug has an invalid or repeated parameter \{order:slug$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{{order}}", allow) // want `the broadcast channel orders\.\{\{order\}\} has an invalid or repeated parameter \{\{order\}\}$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{order}}", allow) // want `the broadcast channel orders\.\{order\}\} has an invalid or repeated parameter \{order\}\}$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders/{order", allow) // want `the broadcast channel orders/\{order isn't a channel name with \{parameters\}$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders{id}/{line", allow) // want `the broadcast channel orders\{id\}/\{line isn't a channel name with \{parameters\}$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders{{order}", allow) // want `the broadcast channel orders\{\{order\} isn't a channel name with \{parameters\}$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{id:int}", allow) // want `the broadcast channel orders\.\{id:int\} has an invalid or repeated parameter \{id:int\}(?<hint> \(write \{id\}\))$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{id:integer}", allow) // want `the broadcast channel orders\.\{id:integer\} has an invalid or repeated parameter \{id:integer\}(?<hint> \(write \{id\}\))$`
	},
	func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{id:number}", allow) // want `the broadcast channel orders\.\{id:number\} has an invalid or repeated parameter \{id:number\}(?<hint> \(write \{id\}\))$`
	},
	func(channel *routing.Channels) {
		channel.Private("orders.{order}", allowUser)
		channel.PrivateRequest("orders.{order}", allow) // want `the broadcast channel orders\.\{order\} is registered twice`
	},
	func(channel *routing.Channels) {
		channel.Private("{table}.{row}", allowUser)
		channel.PrivateRequest("orders.a b", allow) // want `the broadcast channel orders\.a b isn't a channel name with \{parameters\}`
	},
	func(channel *routing.Channels) { channel.Private("orders.{order}", allowUser) },
	func(channel *routing.Channels) { channel.Presence("teams.{team}.rooms.{room}", joinUser) },
	func(channel *routing.Channels) { channel.PrivateRequest("azAZ09_-=@,;.{_id9}", allow) },
	func(channel *routing.Channels) { channel.PresenceRequest(longest+".{a}", join) },
	func(channel *routing.Channels) { channel.PrivateRequest("{order}", allow) },
}
