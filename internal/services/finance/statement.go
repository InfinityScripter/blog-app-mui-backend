package finance

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// Columns of a T-Bank statement. The export uses the same names.
const (
	columnDate        = "Дата операции"
	columnPayDate     = "Дата платежа"
	columnCard        = "Номер карты"
	columnStatus      = "Статус"
	columnAmount      = "Сумма операции"
	columnCurrency    = "Валюта операции"
	columnCashback    = "Кэшбэк"
	columnCategory    = "Категория"
	columnMCC         = "MCC"
	columnDescription = "Описание"
)

const (
	statusDone      = "OK"
	defaultCurrency = "RUB"
	dateLayout      = "02.01.2006 15:04:05"
	monthLayout     = "2006-01"
	// maxAmount is where a float64 still holds kopecks exactly.
	maxAmount = 1e13
)

var errAmount = errors.New("the amount is not a number")

// statement is a parsed file of the bank.
type statement struct {
	operations []entities.FinanceOperation
	// failed counts payments that did not go through.
	failed int
	// bad counts rows without a readable date or amount.
	bad int
}

// bankZone is the time of the bank. Statements do not say the offset.
func bankZone() *time.Location {
	return time.FixedZone("MSK", 3*60*60)
}

// parseStatement reads a CSV file: semicolons, quotes, a decimal comma, Moscow time.
func parseStatement(text string) (statement, error) {
	rows := splitRows(text)

	start := slices.IndexFunc(rows, func(row []string) bool { return slices.Contains(trimCells(row), columnDate) })
	if start < 0 {
		return statement{}, apperr.BadRequest("Это не похоже на CSV-выписку Т-Банка: не нашла колонку «Дата операции»")
	}

	header := trimCells(rows[start])
	if !slices.Contains(header, columnAmount) || !slices.Contains(header, columnDescription) {
		return statement{}, apperr.BadRequest("Это не похоже на CSV-выписку Т-Банка: нет колонок «Сумма операции» и «Описание»")
	}

	var result statement

	for _, cells := range rows[start+1:] {
		row := statementRow{header: header, cells: trimCells(cells)}
		if row.isBlank() {
			continue
		}

		if status := row.get(columnStatus); status != "" && status != statusDone {
			result.failed++

			continue
		}

		operation, err := row.operation()
		if err != nil {
			result.bad++

			continue
		}

		result.operations = append(result.operations, operation)
	}

	return result, nil
}

type statementRow struct {
	header []string
	cells  []string
}

func (r statementRow) isBlank() bool {
	return !slices.ContainsFunc(r.cells, func(cell string) bool { return cell != "" })
}

// get returns an empty text when the statement has no such column or the row is too short.
func (r statementRow) get(column string) string {
	i := slices.Index(r.header, column)
	if i < 0 || i >= len(r.cells) {
		return ""
	}

	return r.cells[i]
}

func (r statementRow) operation() (entities.FinanceOperation, error) {
	at, err := time.ParseInLocation(dateLayout, r.get(columnDate), bankZone())
	if err != nil {
		return entities.FinanceOperation{}, err
	}

	amount, err := parseAmount(r.get(columnAmount))
	if err != nil {
		return entities.FinanceOperation{}, err
	}

	// An unreadable cashback is not a reason to lose the operation.
	cashback, err := parseAmount(r.get(columnCashback))
	if err != nil {
		cashback = 0
	}

	return entities.FinanceOperation{
		At:       at,
		Month:    at.Format(monthLayout),
		PayDate:  r.get(columnPayDate),
		Card:     r.get(columnCard),
		Amount:   amount,
		Currency: cmp.Or(r.get(columnCurrency), defaultCurrency),
		// The bank writes some categories with a non-breaking space.
		BankCategory: strings.ReplaceAll(r.get(columnCategory), "\u00a0", " "),
		MCC:          r.get(columnMCC),
		Description:  r.get(columnDescription),
		Cashback:     cashback,
	}, nil
}

// parseAmount reads "-1 157,30". An empty cell is zero.
func parseAmount(text string) (entities.Kopecks, error) {
	text = strings.Map(func(letter rune) rune {
		if isSpace(letter) {
			return -1
		}

		return letter
	}, text)
	if text == "" {
		return 0, nil
	}

	amount, err := strconv.ParseFloat(strings.Replace(text, ",", ".", 1), 64)
	if err != nil {
		return 0, err
	}

	if math.IsNaN(amount) || math.Abs(amount) > maxAmount {
		return 0, errAmount
	}

	return entities.Kopecks(math.Round(amount * 100)), nil
}

// splitRows splits the text into cells. encoding/csv does not fit: it keeps quotes inside an unquoted cell,
// and the description is a part of the key that finds duplicates.
func splitRows(text string) [][]string {
	var (
		rows   [][]string
		row    []string
		cell   strings.Builder
		quoted bool
	)

	endCell := func() {
		row = append(row, cell.String())
		cell.Reset()
	}

	for i := 0; i < len(text); i++ {
		letter := text[i]

		switch {
		case letter == '"' && quoted && strings.HasPrefix(text[i+1:], `"`):
			cell.WriteByte(letter)

			i++
		case letter == '"':
			quoted = !quoted
		case quoted:
			cell.WriteByte(letter)
		case letter == ';':
			endCell()
		case letter == '\n':
			endCell()

			rows = append(rows, row)
			row = nil
		case letter != '\r':
			cell.WriteByte(letter)
		}
	}

	endCell()

	return append(rows, row)
}

func trimCells(row []string) []string {
	cells := make([]string, len(row))
	for i, cell := range row {
		cells[i] = strings.TrimFunc(cell, isSpace)
	}

	return cells
}

// isSpace also accepts the byte order mark at the start of a file.
func isSpace(letter rune) bool {
	return unicode.IsSpace(letter) || letter == '\ufeff'
}
