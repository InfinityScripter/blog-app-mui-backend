package entities

// BotStatus is what the news bot uses now.
type BotStatus struct {
	IsAlive       bool    `json:"-"`
	IsMockEnabled *bool   `json:"isMockEnabled"`
	Model         *string `json:"model"`
	Provider      *string `json:"provider"`
}

// BotProvider is a provider of language models.
type BotProvider struct {
	HasKey bool   `json:"hasKey"`
	Label  string `json:"label"`
	Name   string `json:"name"`
}

// BotModel is a language model that the bot can use. Tier is free or paid.
type BotModel struct {
	ID   string  `json:"id"`
	Note *string `json:"note"`
	Tier string  `json:"tier"`
}

// BotModelsHealth is the result of a request to every model.
type BotModelsHealth struct {
	Healthy bool            `json:"healthy"`
	Checks  []BotModelCheck `json:"checks"`
}

// BotModelCheck tells how one model answered. Ms is the time in milliseconds.
type BotModelCheck struct {
	Error    *string `json:"error"`
	Label    string  `json:"label"`
	Model    string  `json:"model"`
	Ms       float64 `json:"ms"`
	Ok       bool    `json:"ok"`
	Provider string  `json:"provider"`
}
