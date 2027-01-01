package finance

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// Categories of the bank that several rules use.
const (
	categoryTransfers  = "Переводы"
	categoryTopUps     = "Пополнения"
	categorySalary     = "Зарплата"
	categoryBonuses    = "Бонусы"
	categoryInterest   = "Проценты"
	categoryCash       = "Наличные"
	categoryGovernment = "Госуслуги"
)

const (
	bucketOther = "Остальное"
	// washWindow is how fast a transfer must come back to count as no transfer at all.
	washWindow = 3 * time.Minute
)

// classifier splits operations into flows and gives names to buckets, income sources and merchants.
type classifier struct {
	personal  PersonalRules
	internal  []string
	buckets   []bucketRule
	merchants []merchantAlias
}

func newClassifier(personal PersonalRules) *classifier {
	return &classifier{
		personal:  personal,
		internal:  append(internalDescriptions(), personal.Own.Descriptions...),
		buckets:   bucketRules(personal),
		merchants: merchantAliases(personal),
	}
}

// classify fills the flow, the bucket and the income source. It needs all operations of the ledger:
// a wash pair may come from two statements.
func (c *classifier) classify(operations []entities.FinanceOperation) {
	wash := c.findWashPairs(operations)

	for i := range operations {
		operation := &operations[i]
		operation.Bucket, operation.IncomeSource = "", ""

		switch {
		case c.isInternal(*operation):
			operation.Flow = entities.FinanceFlowInternal
		case wash[i]:
			operation.Flow = entities.FinanceFlowWash
		case c.isIncome(*operation):
			operation.Flow = entities.FinanceFlowIncome
			operation.IncomeSource = c.incomeSource(*operation)
		default:
			operation.Flow = entities.FinanceFlowExpense
			operation.Bucket = c.bucket(*operation)
		}
	}
}

func (c *classifier) isInternal(operation entities.FinanceOperation) bool {
	return slices.Contains(c.internal, operation.Description) ||
		containsAny(operation.Description, c.personal.Own.Parts...)
}

// isIncome leaves a refund of a purchase out: it makes the expense bucket smaller.
func (c *classifier) isIncome(operation entities.FinanceOperation) bool {
	if operation.Amount <= 0 {
		return false
	}

	switch operation.BankCategory {
	case categoryTransfers, categoryTopUps, categorySalary, categoryBonuses, categoryInterest:
		return true
	}

	return containsAny(operation.Description, "Зарплата", "Процент", "УФК") ||
		slices.ContainsFunc(c.personal.Payers, func(rule PayerRule) bool { return rule.matches(operation.Description) })
}

func (c *classifier) incomeSource(operation entities.FinanceOperation) string {
	description := operation.Description

	if operation.BankCategory == categorySalary || strings.Contains(description, "Зарплата") {
		return "Зарплата"
	}

	for _, rule := range c.personal.Payers {
		if rule.Source != "" && rule.matches(description) {
			return rule.Source
		}
	}

	switch {
	case operation.BankCategory == categoryInterest || strings.Contains(description, "Процент"):
		return "Проценты по вкладу"
	case operation.BankCategory == categoryBonuses:
		return "Кэшбэк и бонусы"
	case strings.Contains(description, "УФК"):
		return "Возвраты от государства"
	default:
		return "Переводы от людей"
	}
}

func (c *classifier) bucket(operation entities.FinanceOperation) string {
	lower := strings.ToLower(operation.Description)

	for _, rule := range c.buckets {
		if rule.matches(operation, lower) {
			return rule.bucket
		}
	}

	return bucketOther
}

// merchant returns the name that groups operations in the summary.
func (c *classifier) merchant(description string) string {
	lower := strings.ToLower(description)

	for _, alias := range c.merchants {
		if strings.Contains(lower, alias.part) {
			return alias.name
		}
	}

	return description
}

// findWashPairs returns indexes of transfers that cancel each other: the same text, opposite amounts, minutes apart.
func (c *classifier) findWashPairs(operations []entities.FinanceOperation) map[int]bool {
	type group struct{ incoming, outgoing []int }

	groups := make(map[string]*group)

	for i, operation := range operations {
		if c.isInternal(operation) || !isTransfer(operation) {
			continue
		}

		key := fmt.Sprintf("%d|%s", max(operation.Amount, -operation.Amount), operation.Description)
		if groups[key] == nil {
			groups[key] = new(group)
		}

		switch {
		case operation.Amount > 0:
			groups[key].incoming = append(groups[key].incoming, i)
		case operation.Amount < 0:
			groups[key].outgoing = append(groups[key].outgoing, i)
		}
	}

	wash := make(map[int]bool)

	for _, group := range groups {
		for _, incoming := range group.incoming {
			outgoing, ok := findClosest(operations, incoming, group.outgoing, wash)
			if ok {
				wash[incoming], wash[outgoing] = true, true
			}
		}
	}

	return wash
}

// findClosest returns the nearest candidate in time that has no pair yet. Of two equal ones the first wins.
func findClosest(operations []entities.FinanceOperation, target int, candidates []int, taken map[int]bool) (int, bool) {
	best, bestDistance, found := 0, washWindow, false

	for _, candidate := range candidates {
		distance := operations[target].At.Sub(operations[candidate].At).Abs()
		if taken[candidate] || distance > bestDistance || (found && distance == bestDistance) {
			continue
		}

		best, bestDistance, found = candidate, distance, true
	}

	return best, found
}

func isTransfer(operation entities.FinanceOperation) bool {
	return operation.BankCategory == categoryTransfers || operation.BankCategory == categoryTopUps
}

func containsAny(text string, parts ...string) bool {
	return slices.ContainsFunc(parts, func(part string) bool { return strings.Contains(text, part) })
}
