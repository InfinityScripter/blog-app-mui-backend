// Package finance answers requests about the ledger.
package finance

import (
	"regexp"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

var monthPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

// readRange checks the query parameters from and to. Both are optional.
func readRange(from, to *string) (entities.FinanceRange, error) {
	if from != nil && !monthPattern.MatchString(*from) {
		return entities.FinanceRange{}, apperr.BadRequest("from: Ожидается месяц в формате YYYY-MM")
	}

	if to != nil && !monthPattern.MatchString(*to) {
		return entities.FinanceRange{}, apperr.BadRequest("to: Ожидается месяц в формате YYYY-MM")
	}

	return entities.FinanceRange{From: utils.Value(from), To: utils.Value(to)}, nil
}
