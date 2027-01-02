package finance

import (
	"cmp"
	"slices"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	// defaultMonths is the period of a summary when the client does not choose one.
	defaultMonths = 12

	// A subscription is paid in many months, costs more than a trifle and almost does not change its price.
	subscriptionMinMonths  = 6
	subscriptionMinAverage = entities.Kopecks(50_00)
	// subscriptionSpreadPart is 4: the largest and the smallest payment differ by less than 1/4 of the average.
	subscriptionSpreadPart = 4
	maxSubscriptions       = 15
)

// groups keeps the order in which keys appear, so equal totals always come in the same order.
type groups[T any] struct {
	byKey   map[string]*T
	ordered []*T
}

// get returns the value of the key, or adds the initial one.
func (g *groups[T]) get(key string, initial T) *T {
	if value, ok := g.byKey[key]; ok {
		return value
	}

	if g.byKey == nil {
		g.byKey = make(map[string]*T)
	}

	value := &initial
	g.byKey[key] = value
	g.ordered = append(g.ordered, value)

	return value
}

// section is an expense bucket or an income source while it is counted.
type section struct {
	name      string
	total     entities.Kopecks
	merchants groups[entities.FinanceMerchant]
}

func (s *section) add(merchant string, amount entities.Kopecks) {
	s.total += amount

	entry := s.merchants.get(strings.ToLower(merchant), entities.FinanceMerchant{Name: merchant})
	entry.Total += amount

	// A refund has the opposite sign and is not a payment.
	if amount > 0 {
		entry.Count++
	}
}

// recurring collects the payments of one merchant to find subscriptions.
type recurring struct {
	name     string
	total    entities.Kopecks
	count    int
	months   map[string]bool
	smallest entities.Kopecks
	largest  entities.Kopecks
}

func (r *recurring) add(month string, amount entities.Kopecks) {
	r.total += amount
	r.count++
	r.months[month] = true
	r.smallest = min(r.smallest, amount)
	r.largest = max(r.largest, amount)
}

// isSubscription compares sums instead of averages, so nothing is rounded.
func (r *recurring) isSubscription() bool {
	count := entities.Kopecks(r.count)

	return len(r.months) >= subscriptionMinMonths &&
		r.total > subscriptionMinAverage*count &&
		(r.largest-r.smallest)*subscriptionSpreadPart*count < r.total
}

// average rounds a half up to whole units.
func (r *recurring) average() int {
	return (2*int(r.total) + 100*r.count) / (200 * r.count)
}

// summarize counts the whole ledger. The operations are sorted by time and classified.
func summarize(operations []entities.FinanceOperation, period entities.FinanceRange, merchant func(string) string) entities.FinanceSummary {
	months := summarizeMonths(operations)
	summary := entities.FinanceSummary{Range: completeRange(period, months), Months: months}

	var (
		sources  groups[section]
		buckets  groups[section]
		payments groups[recurring]
	)

	for _, operation := range operations {
		if operation.Month < summary.Range.From || operation.Month > summary.Range.To {
			continue
		}

		name := merchant(operation.Description)
		spent := -operation.Amount

		switch operation.Flow {
		case entities.FinanceFlowInternal:
			summary.InternalVolume += max(operation.Amount, spent)
		case entities.FinanceFlowWash:
			summary.WashVolume += max(operation.Amount, spent)
		case entities.FinanceFlowIncome:
			summary.Income += operation.Amount
			sources.get(operation.IncomeSource, section{name: operation.IncomeSource}).add(name, operation.Amount)
		case entities.FinanceFlowExpense:
			summary.Expense += spent
			buckets.get(operation.Bucket, section{name: operation.Bucket}).add(name, spent)

			if spent > 0 {
				initial := recurring{name: name, months: make(map[string]bool), smallest: spent}
				payments.get(strings.ToLower(name), initial).add(operation.Month, spent)
			}
		}
	}

	summary.IncomeSources = sortSections(sources.ordered)
	summary.Buckets = sortSections(buckets.ordered)
	summary.Subscriptions = findSubscriptions(payments.ordered)

	return summary
}

func summarizeMonths(operations []entities.FinanceOperation) []entities.FinanceMonth {
	var months groups[entities.FinanceMonth]

	for _, operation := range operations {
		month := months.get(operation.Month, entities.FinanceMonth{Month: operation.Month})
		month.Operations++

		switch operation.Flow {
		case entities.FinanceFlowIncome:
			month.Income += operation.Amount
		case entities.FinanceFlowExpense:
			month.Expense -= operation.Amount
		case entities.FinanceFlowInternal, entities.FinanceFlowWash:
		}
	}

	list := make([]entities.FinanceMonth, 0, len(months.ordered))
	for _, month := range months.ordered {
		list = append(list, *month)
	}

	slices.SortFunc(list, func(a, b entities.FinanceMonth) int { return cmp.Compare(a.Month, b.Month) })

	return list
}

// completeRange fills the missing ends: the period stops at the last month with operations.
func completeRange(period entities.FinanceRange, months []entities.FinanceMonth) entities.FinanceRange {
	if len(months) == 0 {
		return period
	}

	return entities.FinanceRange{
		From: cmp.Or(period.From, months[max(0, len(months)-defaultMonths)].Month),
		To:   cmp.Or(period.To, months[len(months)-1].Month),
	}
}

// sortSections puts the largest totals first and drops what a refund brought to zero.
func sortSections(sections []*section) []entities.FinanceGroup {
	list := make([]entities.FinanceGroup, 0, len(sections))

	for _, item := range sections {
		if item.total == 0 {
			continue
		}

		group := entities.FinanceGroup{Name: item.name, Total: item.total}

		for _, merchant := range item.merchants.ordered {
			if merchant.Total != 0 {
				group.Merchants = append(group.Merchants, *merchant)
			}
		}

		slices.SortStableFunc(group.Merchants, func(a, b entities.FinanceMerchant) int { return cmp.Compare(b.Total, a.Total) })

		list = append(list, group)
	}

	slices.SortStableFunc(list, func(a, b entities.FinanceGroup) int { return cmp.Compare(b.Total, a.Total) })

	return list
}

func findSubscriptions(payments []*recurring) []entities.FinanceSubscription {
	list := make([]entities.FinanceSubscription, 0, maxSubscriptions)

	for _, item := range payments {
		if item.isSubscription() {
			list = append(list, entities.FinanceSubscription{
				Name:    item.name,
				Average: item.average(),
				Months:  len(item.months),
				Total:   item.total,
			})
		}
	}

	slices.SortStableFunc(list, func(a, b entities.FinanceSubscription) int { return cmp.Compare(b.Total, a.Total) })

	return list[:min(len(list), maxSubscriptions)]
}
