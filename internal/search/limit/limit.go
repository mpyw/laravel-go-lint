// Package limit reports the Limit of a search of go.laravel.com/search that a
// paginator runs, which has a page size of its own.
package limit

import (
	"go/constant"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/search/chain"
)

// Run reports each Limit of a search that only Paginate or SimplePaginate runs
// (search/query.go:271, :306). The framework refuses one below 1, so there is no report
// of that. The report names no fix: the number may be the size of a page, or the most
// models of all pages.
func Run(pass *analysis.Pass, chains []chain.Chain) {
	for _, c := range chains {
		if !strings.HasSuffix(c.Run.Name, "Paginate") {
			continue
		}
		for _, step := range c.Steps {
			if step.Name != "Limit" || step.Shared {
				continue
			}
			if n := pass.TypesInfo.Types[step.Args[0]].Value; n != nil && constant.Sign(n) < 1 {
				continue
			}
			pass.ReportRangef(step.At, "Limit has no effect on this search, since %s has a page size of its own, and its pages go on past the limit", c.Run.Name)
		}
	}
}
