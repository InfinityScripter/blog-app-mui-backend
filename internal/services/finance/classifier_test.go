package finance

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	flowIncome   = entities.FinanceFlowIncome
	flowExpense  = entities.FinanceFlowExpense
	flowInternal = entities.FinanceFlowInternal
	flowWash     = entities.FinanceFlowWash
)

const testRules = `{
	"own": {"descriptions": ["Иван И."], "parts": ["Иванов Иван"]},
	"payers": [{"part": "Петрова Анна", "source": "Семья"}, {"part": "Петрова"}],
	"transferBuckets": {"Анна П.": "Семья"},
	"merchants": [{"part": "Sidorov", "name": "Ветклиника", "bucket": "Питомцы"}, {"part": "кафе у", "name": "Кафе"}]
}`

func newTestClassifier(t *testing.T) *classifier {
	t.Helper()

	rules, err := ParsePersonalRules(testRules)
	require.NoError(t, err)

	return newClassifier(rules)
}

func TestClassify(t *testing.T) {
	cases := []struct {
		category    string
		description string
		amount      entities.Kopecks
		flow        entities.FinanceFlow
		label       string // the bucket or the income source
	}{
		{"Переводы", "Закрытие вклада Т-Банк", 100, flowInternal, ""},
		{"Переводы", "Иван И.", -100, flowInternal, ""},
		{"Другое", "Перевод. Иванов Иван Иванович", 100, flowInternal, ""},

		{"Зарплата", "ООО Ромашка", 100, flowIncome, "Зарплата"},
		{"Другое", "Зарплата за май, Петрова Анна", 100, flowIncome, "Зарплата"},
		{"Другое", "ИП ПЕТРОВА АННА", 100, flowIncome, "Семья"},
		{"Бонусы", "Петрова Ольга", 100, flowIncome, "Кэшбэк и бонусы"},
		{"Бонусы", "Проценты на остаток", 100, flowIncome, "Проценты по вкладу"},
		{"Другое", "УФК по городу", 100, flowIncome, "Возвраты от государства"},
		{"Пополнения", "Ольга К.", 100, flowIncome, "Переводы от людей"},

		// A refund stays in the bucket of the purchase, and so does a zero amount.
		{"Супермаркеты", "Лавка", 100, flowExpense, "Продукты (супермаркеты)"},
		{"Зарплата", "Возврат", 0, flowExpense, "Остальное"},

		// The order of the rules: a part of the description beats the category of the bank.
		{"Переводы", "ОАО Ардшинбанк", -100, flowExpense, "ИИ-инструменты"},
		{"Переводы", "ФНС России", -100, flowExpense, "Налоги"},
		{"Переводы", "Анна П.", -100, flowExpense, "Семья"},
		{"Супермаркеты", "Анна П.", -100, flowExpense, "Продукты (супермаркеты)"},
		{"Переводы", "ИП Sidorov", -100, flowExpense, "Переводы другим людям"},
		{"Медицина", "ИП SIDOROV", -100, flowExpense, "Питомцы"},
		{"Аптеки", "Зоотовары", -100, flowExpense, "Питомцы"},
		{"Другое", "Platido", -100, flowExpense, "ЖКХ и квартира"},
		{"Заправки", "Club-S", -100, flowExpense, "Авто: ремонт и сервис"},
		{"Заправки", "АЗС", -100, flowExpense, "Авто: топливо и мойка"},
		{"Госуслуги", "Налоговый сбор", -100, flowExpense, "Налоги"},
		{"Госуслуги", "Пошлина", -100, flowExpense, "Госпошлины"},
		{"Наличные", "Снятие в банкомате", -100, flowExpense, "Снятие наличных"},
		{"Наличные", "Комиссия", -100, flowExpense, "Комиссии и финсервисы"},
		{"Финансы", "Страхование", -100, flowExpense, "Страховки"},
		{"", "Неизвестно", -100, flowExpense, "Остальное"},
	}

	for _, tc := range cases {
		t.Run(tc.category+"/"+tc.description, func(t *testing.T) {
			// An old classification must not survive.
			operations := []entities.FinanceOperation{{
				BankCategory: tc.category, Description: tc.description, Amount: tc.amount, Bucket: "old", IncomeSource: "old",
			}}

			newTestClassifier(t).classify(operations)

			require.Equal(t, tc.flow, operations[0].Flow)
			require.Equal(t, tc.label, operations[0].Bucket+operations[0].IncomeSource)
			require.Equal(t, tc.flow == flowExpense, operations[0].Bucket != "")
		})
	}
}

func TestClassifyWashPairs(t *testing.T) {
	start := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	transfer := func(after time.Duration, amount entities.Kopecks, description string) entities.FinanceOperation {
		return entities.FinanceOperation{At: start.Add(after), Amount: amount, BankCategory: "Переводы", Description: description}
	}
	flows := func(operations ...entities.FinanceOperation) []entities.FinanceFlow {
		newTestClassifier(t).classify(operations)

		result := make([]entities.FinanceFlow, 0, len(operations))
		for _, operation := range operations {
			result = append(result, operation.Flow)
		}

		return result
	}

	purchase := transfer(time.Second, 100, "Ольга К.")
	purchase.BankCategory = "Супермаркеты"

	require.Equal(t, []entities.FinanceFlow{flowWash, flowWash},
		flows(transfer(0, -100, "Ольга К."), transfer(3*time.Minute, 100, "Ольга К.")))
	require.Equal(t, []entities.FinanceFlow{flowExpense, flowIncome},
		flows(transfer(0, -100, "Ольга К."), transfer(3*time.Minute+time.Second, 100, "Ольга К.")))
	// The nearest payment gets the pair, and every operation has at most one.
	require.Equal(t, []entities.FinanceFlow{flowExpense, flowWash, flowWash, flowIncome},
		flows(
			transfer(0, -100, "Ольга К."),
			transfer(time.Minute, -100, "Ольга К."),
			transfer(2*time.Minute, 100, "Ольга К."),
			transfer(5*time.Minute, 100, "Ольга К."),
		))
	// Another person, another amount, a purchase and own accounts do not make a pair.
	require.Equal(t, []entities.FinanceFlow{flowExpense, flowIncome, flowIncome, flowExpense, flowInternal, flowInternal},
		flows(
			transfer(0, -100, "Ольга К."),
			transfer(0, 100, "Олег К."),
			transfer(0, 101, "Ольга К."),
			purchase,
			transfer(0, -100, "Пополнение вклада"),
			transfer(0, 100, "Пополнение вклада"),
		))
}

func TestMerchant(t *testing.T) {
	classifier := newTestClassifier(t)

	require.Equal(t, "Ветклиника", classifier.merchant("IP SIDOROV"))
	require.Equal(t, "Кафе", classifier.merchant("Кафе у моря"))
	require.Equal(t, "Pho-King", classifier.merchant("PHOKING SPB"))
	require.Equal(t, "Лавка", classifier.merchant("Лавка"))
}

func TestParsePersonalRulesRefuses(t *testing.T) {
	for _, text := range []string{
		"{",
		`{} and more`,
		`{"unknown": 1}`,
		`{"own": {"parts": [""]}}`,
		`{"own": {"descriptions": [" "]}}`,
		`{"payers": [{"part": " "}]}`,
		`{"payers": [{"part": "Петрова", "source": " "}]}`,
		`{"merchants": [{"name": "Кафе"}]}`,
		`{"merchants": [{"part": "кафе", "bucket": "Кафе"}]}`,
		`{"merchants": [{"part": "кафе", "name": "Кафе", "bucket": "Кафе "}]}`,
		`{"transferBuckets": {"Анна П.": ""}}`,
	} {
		_, err := ParsePersonalRules(text)
		require.Error(t, err, text)
	}
}

// A failed deploy prints the error to a public log, and keys of these rules are names of people.
func TestParsePersonalRulesNamesOnlyThePlaceOfAMistake(t *testing.T) {
	for text, want := range map[string]string{
		`{"Анна П.": "Семья"}`:                                  "near character 1",
		`{"transferBuckets": {"Анна П.": 5}}`:                   "near character 32",
		`{"transferBuckets": {"Анна П.": {"часть": "Семья"}}}`:  "near character 32",
		`{"transferBuckets": {"Анна П.": "a", "Анна П.": "b"}}`: "near character 37",
		"{\"transferBuckets\": {\"Анна П.\": \"a\nb\"}}":        "near character 34",
	} {
		_, err := ParsePersonalRules(text)
		require.EqualError(t, err, "finance: parse personal rules: a mistake "+want, text)
	}
}

func TestPersonalRulesIsConfigured(t *testing.T) {
	for text, want := range map[string]bool{"": false, "{}": true, testRules: true} {
		rules, err := ParsePersonalRules(text)
		require.NoError(t, err)
		require.Equal(t, want, rules.IsConfigured(), text)
	}
}
