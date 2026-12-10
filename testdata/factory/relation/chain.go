package relation

// Chains holds chains of factory methods. The analyzer checks each
// method on its own, so a report is the panic its method makes when the
// program reaches it, which an earlier method can keep it from. The
// oracle doesn't run it: the framework stops at the chain's first panic,
// which here comes before a reported one or is the first of two.
func Chains() {
	// For passes Associated's checks, so it isn't reported, then panics
	// on the nil parent in words no analyzer gives, before Has runs.
	posts.For("user", nil).Has("zzz", 1, comments) // want `Post has no relationship "zzz": its relationships are user, comments`
	// Both are reported. The framework panics on the first.
	users.Has("zzz", 1, posts).Has("yyy", 1, posts) // want `User has no relationship "zzz": its relationships are country, posts, roles, image, comments` `User has no relationship "yyy": its relationships are country, posts, roles, image, comments`
}
