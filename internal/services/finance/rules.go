package finance

import (
	"slices"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// bucketRule gives an expense bucket when the category, the description or a part of the description fits.
type bucketRule struct {
	bucket       string
	categories   []string
	descriptions []string
	// parts are in lower case.
	parts []string
	// within limits the rule to these categories of the bank.
	within []string
}

func (r bucketRule) matches(operation entities.FinanceOperation, lowerDescription string) bool {
	if len(r.within) > 0 && !slices.Contains(r.within, operation.BankCategory) {
		return false
	}

	return slices.Contains(r.categories, operation.BankCategory) ||
		slices.Contains(r.descriptions, operation.Description) ||
		containsAny(lowerDescription, r.parts...)
}

// bucketRules are in the order of priority, the first match wins.
func bucketRules(personal PersonalRules) []bucketRule {
	transfers := []string{categoryTransfers, categoryTopUps}
	rules := []bucketRule{
		{bucket: "ИИ-инструменты", parts: []string{"ардшин", "ardshin"}},
		{bucket: "Маркетплейсы", descriptions: []string{"Пополнение от организации"}},
		{bucket: "Налоги", parts: []string{"федеральная налоговая", "фнс"}},
		{bucket: "Путешествия", categories: []string{"Турагентства"}, parts: []string{"лимон трэвел", "limon trevel"}},
	}

	for description, bucket := range personal.TransferBuckets {
		rules = append(rules, bucketRule{bucket: bucket, within: transfers, descriptions: []string{description}})
	}

	rules = append(
		rules,
		bucketRule{bucket: "Переводы другим людям", categories: transfers},
		bucketRule{bucket: "ЖКХ и квартира", categories: []string{"ЖКХ"}, descriptions: []string{"Дом онлайн", "Platido"}},
		bucketRule{bucket: "Подписки и домены", descriptions: []string{"Продамус"}, parts: []string{"подписка", "рег.ру"}},
	)

	for _, merchant := range personal.Merchants {
		if merchant.Bucket != "" {
			rules = append(rules, bucketRule{bucket: merchant.Bucket, parts: []string{strings.ToLower(merchant.Part)}})
		}
	}

	return append(
		rules,
		bucketRule{bucket: "Питомцы", categories: []string{"Животные"}, parts: []string{"petshop", "зоо", "ferret", "четыре лапы"}},
		bucketRule{bucket: "Медицина (клиники)", categories: []string{"Медицина"}},
		bucketRule{bucket: "Аптеки", categories: []string{"Аптеки"}},
		bucketRule{bucket: "Продукты (супермаркеты)", categories: []string{"Супермаркеты"}},
		bucketRule{bucket: "Кафе, фастфуд, доставка", categories: []string{"Фастфуд", "Рестораны"}},
		bucketRule{bucket: "Авто: ремонт и сервис", descriptions: []string{"Club-S"}},
		bucketRule{bucket: "Авто: топливо и мойка", categories: []string{"Заправки"}},
		bucketRule{bucket: "Авто: ремонт и сервис", categories: []string{"Автоуслуги", "Автосалоны"}, parts: []string{"парковка"}},
		bucketRule{bucket: "Транспорт и такси", categories: []string{"Местный транспорт", "Такси"}},
		bucketRule{bucket: "Одежда и обувь", categories: []string{"Одежда и обувь"}},
		bucketRule{bucket: "Налоги", within: []string{categoryGovernment}, parts: []string{"налогов"}},
		bucketRule{bucket: "Госпошлины", categories: []string{categoryGovernment}},
		bucketRule{bucket: "Снятие наличных", within: []string{categoryCash}, parts: []string{"нятие"}},
		bucketRule{bucket: "Страховки", parts: []string{"сравни", "страхование"}},
		bucketRule{
			bucket:       "Связь и интернет",
			descriptions: []string{"еТелеком", "AT HOME Домашние Сети", "Билайн", "Совкомбанк"},
			parts:        []string{"arbital"},
		},
		bucketRule{bucket: "Комиссии и финсервисы", categories: []string{"Финансы", "Услуги банка", categoryCash}},
		bucketRule{bucket: "Игры и цифровые товары", categories: []string{"Цифровые товары"}},
		bucketRule{bucket: "Маркетплейсы", categories: []string{"Маркетплейсы"}},
		bucketRule{bucket: "Красота и уход", categories: []string{"Красота"}},
		bucketRule{bucket: "Цветы и подарки", categories: []string{"Цветы"}},
		bucketRule{bucket: "Дом и ремонт", categories: []string{"Ремонт и мебель"}},
		bucketRule{bucket: "Связь и интернет", categories: []string{"Связь", "Мобильная связь"}},
		bucketRule{bucket: "Хозтовары и разное", categories: []string{"Различные товары"}},
	)
}

// internalDescriptions are texts of the bank for moves between own accounts.
func internalDescriptions() []string {
	return []string{
		"Между своими счетами",
		"Перевод между счетами",
		"Перевод собственных средств на счет. НДС не облагается.",
		"Пополнение через Райффайзенбанк",
		"Пополнение счета",
		"Закрытие вклада Т-Банк",
		"Пополнение вклада",
		"Первичное пополнение вклада",
		"Частичное изъятие вклада Т-Банк",
		"Перевод для закрытия накопительного счета",
		"Внесение наличных через банкомат Т-Банк",
		"Пополнение брокерского счета",
		"Вывод с брокерского счета",
		"Перевод с карты",
	}
}

// merchantAlias gives one readable name to all spellings of a merchant.
type merchantAlias struct {
	// part is in lower case.
	part string
	name string
}

func merchantAliases(personal PersonalRules) []merchantAlias {
	aliases := make([]merchantAlias, 0, len(personal.Merchants))

	for _, merchant := range personal.Merchants {
		aliases = append(aliases, merchantAlias{part: strings.ToLower(merchant.Part), name: merchant.Name})
	}

	return append(
		aliases,
		merchantAlias{"steambuy", "Steambuy (ключи игр)"},
		merchantAlias{"plati.market", "Plati.Market (ключи игр)"},
		merchantAlias{"arbital", "Arbital (интернет)"},
		merchantAlias{"метрополь", "Метрополь (Казань)"},
		merchantAlias{"лимон", "Лимон Трэвел (туры)"},
		merchantAlias{"limon", "Лимон Трэвел (туры)"},
		merchantAlias{"offprice", "OFFPRICE"},
		merchantAlias{"пятёрочка", "Пятёрочка (+доставка)"},
		merchantAlias{"снятие в банкомате", "Снятие в банкомате"},
		merchantAlias{"shaverlend", "Shaverlend (шаверма)"},
		merchantAlias{"федеральная налоговая", "Налоговая (ФНС)"},
		merchantAlias{"дом онлайн", "Дом онлайн/Platido (квартплата)"},
		merchantAlias{"platido", "Дом онлайн/Platido (квартплата)"},
		merchantAlias{"еирц", "ЕИРЦ СПб (коммуналка)"},
		merchantAlias{"i24", "Клиника I24 (стоматология)"},
		merchantAlias{"fit service", "FIT Service (автосервис)"},
		merchantAlias{"rostic", "Rostic's"},
		merchantAlias{"pho-king", "Pho-King"},
		merchantAlias{"phoking", "Pho-King"},
		merchantAlias{"evo_soprano", "Салон Evo Soprano"},
		merchantAlias{"technology", "Technology (финсервис)"},
		merchantAlias{"достаевский", "Достаевский (доставка)"},
		merchantAlias{"достоевский", "Достаевский (доставка)"},
		merchantAlias{"ардшин", "ОАО Ардшинбанк (ИИ-подписки)"},
	)
}
