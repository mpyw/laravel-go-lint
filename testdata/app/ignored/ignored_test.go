package ignored

// An Added is a command of a test, whose name comes before that of Mixed. The method that
// both have from aside has its report for Mixed, whether the tests are read or not.
type Added struct {
	runs
	aside
}

// A Lone is embedded in no command but one of a test, so it has no report.
type (
	Lone   struct{}
	Tested struct {
		runs
		Lone
	}
)

// Aliases gives one name.
func (Tested) Aliases() string { return "tested" } // want `ignored\.Tested has no alias, since its Aliases method has the wrong signature: declare it as Aliases\(\) \[\]string`
