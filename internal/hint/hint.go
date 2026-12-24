// Package hint adds a few words of ours to a report in the framework's words, where
// those don't show what to change. The words stay whole, and each hint follows them in
// parentheses. A want marks the hints, so that the oracle and the site list compare the
// framework's words without them.
package hint

// Add returns words with each hint after them. An empty hint is none. Words that are
// empty, since what the framework says isn't known, stay so.
func Add(words string, hints ...string) string {
	if words == "" {
		return ""
	}
	for _, hint := range hints {
		if hint != "" {
			words += " (" + hint + ")"
		}
	}

	return words
}
