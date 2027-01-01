package entities

import (
	"time"
)

// Kopecks is an amount of money in hundredths of its currency. Sums of integers stay exact.
type Kopecks int64

// Float returns the amount in whole units, the format of the API.
func (k Kopecks) Float() float64 {
	return float64(k) / 100
}

// FinanceFlow says what an operation means for the budget.
type FinanceFlow string

// Values of finance_operations.flow.
const (
	FinanceFlowIncome  FinanceFlow = "income"
	FinanceFlowExpense FinanceFlow = "expense"
	// FinanceFlowInternal is money that moves between own accounts.
	FinanceFlowInternal FinanceFlow = "internal"
	// FinanceFlowWash is a transfer that came back within minutes.
	FinanceFlowWash FinanceFlow = "wash"
)

// FinanceOperation is one row of a bank statement with its classification.
type FinanceOperation struct {
	ID string    `db:"id"`
	At time.Time `db:"op_at"`
	// Month is YYYY-MM of the date in the statement.
	Month        string      `db:"ym"`
	PayDate      string      `db:"pay_date"`
	Card         string      `db:"card"`
	Amount       Kopecks     `db:"amount"`
	Currency     string      `db:"currency"`
	BankCategory string      `db:"bank_category"`
	MCC          string      `db:"mcc"`
	Description  string      `db:"description"`
	Cashback     Kopecks     `db:"cashback"`
	Flow         FinanceFlow `db:"flow"`
	// Bucket is the expense category, empty for other flows.
	Bucket string `db:"bucket"`
	// IncomeSource is where the income came from, empty for other flows.
	IncomeSource string `db:"income_source"`
}

// FinanceRange is a period of months YYYY-MM, both ends are included. An empty end does not limit the period.
type FinanceRange struct {
	From string
	To   string
}

// FinanceTarget selects operations of one expense bucket or of one income source.
type FinanceTarget struct {
	Bucket       string
	IncomeSource string
	Range        FinanceRange
}

// FinanceImportResult counts rows of an imported statement.
type FinanceImportResult struct {
	Inserted int
	// Duplicates are operations that the ledger already had.
	Duplicates int
	// SkippedFailed are payments that did not go through.
	SkippedFailed int
	// BadRows have no readable date or amount.
	BadRows int
}

// FinanceSummary describes the ledger for one period.
type FinanceSummary struct {
	// Range is the period that was used. Both ends are empty when the ledger is empty.
	Range FinanceRange
	// Months covers the whole ledger, not only the period.
	Months         []FinanceMonth
	Income         Kopecks
	Expense        Kopecks
	IncomeSources  []FinanceGroup
	Buckets        []FinanceGroup
	Subscriptions  []FinanceSubscription
	InternalVolume Kopecks
	WashVolume     Kopecks
}

// FinanceMonth has the totals of one month.
type FinanceMonth struct {
	Month      string
	Income     Kopecks
	Expense    Kopecks
	Operations int
}

// FinanceGroup is an expense bucket or an income source, the largest merchants first.
type FinanceGroup struct {
	Name      string
	Total     Kopecks
	Merchants []FinanceMerchant
}

// FinanceMerchant is who got the money or who sent it.
type FinanceMerchant struct {
	Name  string
	Total Kopecks
	// Count is the number of payments without refunds.
	Count int
}

// FinanceSubscription is a merchant with almost equal payments in many months.
type FinanceSubscription struct {
	Name string
	// Average is in whole units.
	Average int
	Months  int
	Total   Kopecks
}
