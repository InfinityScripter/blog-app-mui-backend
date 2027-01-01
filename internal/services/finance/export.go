package finance

import (
	"fmt"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	// byteOrderMark makes Excel read the file as UTF-8.
	byteOrderMark = "\ufeff"
	zeroAmount    = "0,00"
)

// formatCSV writes the columns of a bank statement, so the import can read the file back, and the classification.
func formatCSV(operations []entities.FinanceOperation) string {
	var file strings.Builder

	file.WriteString(byteOrderMark)
	writeRow(&file, []string{
		columnDate,
		columnPayDate,
		columnCard,
		columnStatus,
		columnAmount,
		columnCurrency,
		"Сумма платежа",
		"Валюта платежа",
		columnCashback,
		columnCategory,
		columnMCC,
		columnDescription,
		"Бонусы (включая кэшбэк)",
		"Округление на инвесткопилку",
		"Сумма операции с округлением",
		"Поток",
		"Категория учёта",
		"Источник дохода",
	})

	for _, operation := range operations {
		amount := formatAmount(operation.Amount)

		cashback := ""
		if operation.Cashback != 0 {
			cashback = formatAmount(operation.Cashback)
		}

		file.WriteByte('\n')
		writeRow(&file, []string{
			operation.At.In(bankZone()).Format(dateLayout),
			operation.PayDate,
			operation.Card,
			statusDone,
			amount,
			operation.Currency,
			amount,
			operation.Currency,
			cashback,
			escapeFormula(operation.BankCategory),
			escapeFormula(operation.MCC),
			escapeFormula(operation.Description),
			zeroAmount,
			zeroAmount,
			amount,
			string(operation.Flow),
			operation.Bucket,
			operation.IncomeSource,
		})
	}

	return file.String()
}

func writeRow(file *strings.Builder, cells []string) {
	for i, cell := range cells {
		if i > 0 {
			file.WriteByte(';')
		}

		file.WriteString(`"` + strings.ReplaceAll(cell, `"`, `""`) + `"`)
	}
}

func formatAmount(amount entities.Kopecks) string {
	sign := ""
	if amount < 0 {
		sign, amount = "-", -amount
	}

	return fmt.Sprintf("%s%d,%02d", sign, amount/100, amount%100)
}

// escapeFormula stops a spreadsheet from running a text as a formula: the sender of a transfer writes
// the description. A minus stays as it is, many normal texts start with it.
func escapeFormula(text string) string {
	if text != "" && strings.ContainsRune("=+@\t", rune(text[0])) {
		return "'" + text
	}

	return text
}
