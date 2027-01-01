package finance

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func TestFormatCSVReadsBack(t *testing.T) {
	operation := entities.FinanceOperation{
		// Moscow had another offset in 2013. The file must show the time of the statement anyway.
		At:           time.Date(2013, 7, 1, 0, 0, 5, 0, bankZone()),
		Month:        "2013-07",
		PayDate:      "02.07.2013",
		Card:         "*1234",
		Amount:       -7,
		Currency:     "EUR",
		BankCategory: "Супермаркеты",
		MCC:          "5411",
		Description:  `Лавка "У дома"; зал 2`,
		Cashback:     1_05,
	}

	file := formatCSV([]entities.FinanceOperation{operation})

	require.True(t, strings.HasPrefix(file, "\ufeff\"Дата операции\";"))
	require.Contains(t, file, "\n\"01.07.2013 00:00:05\";\"02.07.2013\";\"*1234\";\"OK\";\"-0,07\";\"EUR\";\"-0,07\";\"EUR\";\"1,05\";")

	parsed, err := parseStatement(file)
	require.NoError(t, err)
	require.Equal(t, operation.At.UTC(), parsed.operations[0].At.UTC())

	parsed.operations[0].At = operation.At
	require.Equal(t, []entities.FinanceOperation{operation}, parsed.operations)
}

func TestEscapeFormula(t *testing.T) {
	for text, want := range map[string]string{
		"":             "",
		"=1+1":         "'=1+1",
		"+7 900":       "'+7 900",
		"@user":        "'@user",
		"\tx":          "'\tx",
		"-5% discount": "-5% discount",
		"Лавка":        "Лавка",
	} {
		require.Equal(t, want, escapeFormula(text))
	}
}
