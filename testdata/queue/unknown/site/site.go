// Package site gets its application from the package listing, and knows the package
// sender only through that.
package site

import "example.com/app/queue/unknown/listing"

// Options are those of the application.
var Options = listing.Options
