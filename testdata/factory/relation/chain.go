package relation

// Chains holds chains of factory methods. The analyzer checks each
// method on its own, so a report is the panic its method makes when the
// program reaches it, which an earlier method can keep it from. The
// oracle doesn't run it: the framework stops at the chain's first panic,
// which here comes before a reported one or is the first of two.
func Chains() {
	// Both are reported. For panics on the nil parent before it finds the
	// relationship, so Has never runs.
	posts.For(nil, "user").Has(1, comments, "zzz") // want `For takes a model or a factory, but was given a <nil>` `Post has no relationship "zzz": its relationships are user, comments`
	// Both are reported. The framework panics on the first.
	users.Has(1, posts, "zzz").Has(1, posts, "yyy") // want `User has no relationship "zzz": its relationships are country, posts, roles, image, comments` `User has no relationship "yyy": its relationships are country, posts, roles, image, comments`
}
