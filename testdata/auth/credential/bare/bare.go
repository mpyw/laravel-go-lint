// Package bare holds a user in a package that doesn't import the framework, as a domain's
// own does.
package bare

type Member struct{ ID, Name, Password string }

func (m Member) AuthIdentifier() string    { return m.ID }
func (m Member) AuthPassword() string      { return m.Password }
func (m Member) AuthRememberToken() string { return "" }

func (m *Member) Rename(name string) { m.Name = name }
