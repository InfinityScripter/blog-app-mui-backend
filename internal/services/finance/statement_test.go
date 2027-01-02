package finance

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func TestParseStatement(t *testing.T) {
	// The mark at the start, \r\n, a preamble, a non-breaking space and a line break inside a cell.
	text := "\ufeffВыписка за июль\r\n" +
		`"Дата операции";"Дата платежа";"Номер карты";"Статус";"Сумма операции";"Валюта операции";"Кэшбэк";"Категория";"MCC";"Описание"` + "\r\n" +
		`"01.07.2026 00:00:05";"02.07.2026";"*1234";"OK";"-1 157,30";"USD";"11,57";"Ремонт` + "\u00a0" + `и мебель";"5200";"Магазин ""Гвоздь""` + "\n" + `у дома"` + "\r\n" +
		`"02.07.2026 10:00:00";;;"FAILED";"-5,00";"RUB";;;;"Не прошло"` + "\r\n" +
		`"31.06.2026 10:00:00";;;"OK";"-5,00";"RUB";;;;"Нет такого дня"` + "\r\n" +
		`"03.07.2026 10:00:00";;;"OK";"пять";"RUB";;;;"Нет суммы"` + "\r\n" +
		`;;;` + "\r\n" +
		`03.07.2026 10:00:00;;;;5;;x;;;Ларёк "У дома"`

	parsed, err := parseStatement(text)

	require.NoError(t, err)
	require.Equal(t, 1, parsed.failed)
	require.Equal(t, 2, parsed.bad)
	require.Len(t, parsed.operations, 2)

	first := parsed.operations[0]
	require.Equal(t, "2026-06-30T21:00:05Z", first.At.UTC().Format(time.RFC3339))

	first.At = time.Time{}
	require.Equal(t, entities.FinanceOperation{
		Month:        "2026-07",
		PayDate:      "02.07.2026",
		Card:         "*1234",
		Amount:       -1157_30,
		Currency:     "USD",
		BankCategory: "Ремонт и мебель",
		MCC:          "5200",
		Description:  "Магазин \"Гвоздь\"\nу дома",
		Cashback:     11_57,
	}, first)

	second := parsed.operations[1]
	require.Equal(t, "Ларёк У дома", second.Description)
	require.Equal(t, entities.Kopecks(5_00), second.Amount)
	require.Equal(t, "RUB", second.Currency)
	require.Zero(t, second.Cashback)
}

func TestParseStatementRefusesOtherFiles(t *testing.T) {
	for text, message := range map[string]string{
		"hello;world\n1;2": "не нашла колонку «Дата операции»",
		"Дата операции;Описание\n1;text": "нет колонок «Сумма операции» и «Описание»",
	} {
		_, err := parseStatement(text)
		require.ErrorContains(t, err, message)
	}
}

func TestParseAmount(t *testing.T) {
	cases := map[string]entities.Kopecks{
		"":                  0,
		"0,1":               10,
		"-0,29":             -29,
		"1\u00a0532 532,76": 1_532_532_76,
		"9999999999999,99":  999_999_999_999_999,
		"+7.5":              7_50,
	}
	for text, want := range cases {
		amount, err := parseAmount(text)
		require.NoError(t, err, text)
		require.Equal(t, want, amount, text)
	}

	for _, text := range []string{"NaN", "inf", "1,234,5", "−5", "1e300"} {
		_, err := parseAmount(text)
		require.Error(t, err, text)
	}
}
