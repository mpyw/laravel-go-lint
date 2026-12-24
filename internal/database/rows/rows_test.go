package rows

import (
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestWordsAreTheFrameworks holds the order of what Rows checks, and its words, to
// the framework's source.
func TestWordsAreTheFrameworks(t *testing.T) {
	sources := framework.Sources(framework.Builders(t)[0])
	for name, parts := range map[string][]string{
		"Rows": {`{
	list := reflect.ValueOf(rows)
	if list.Kind() != reflect.Slice && list.Kind() != reflect.Array {
		return Expr{err: fmt.Errorf("db: ` + strings.ReplaceAll(sliceFormat, "%s", "%T") + `", rows)}
	}
	if list.Len() == 0 || len(columns) == 0 {
		return Expr{err: errors.New("db: ` + emptyWords + `")}
	}
`, `
			fields := Fields(t)
`},
		"appendRowValues": {`{
	for row.Kind() == reflect.Pointer || row.Kind() == reflect.Interface {
`, `
	case reflect.Map:
`, `
	case reflect.Struct:
		fields := structFields(row.Type())
		for _, column := range columns {
			index, ok := fields[column]
			if !ok {
				return nil, fmt.Errorf("db: ` + columnFormat + `", row.Type(), column)
			}
`, `
	default:
		return nil, fmt.Errorf("db: ` + rowFormat + `", row.Type())
`},
	} {
		for _, part := range parts {
			if !strings.Contains(sources[name], part) {
				t.Errorf("%s is\n%s\nwithout\n%s", name, sources[name], part)
			}
		}
	}
}
