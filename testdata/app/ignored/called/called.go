// Package called notes the methods of a command that the framework calls.
package called

// Names are the names of the optional methods that ran, in order.
var Names []string

// Note adds a name.
func Note(name string) { Names = append(Names, name) }
