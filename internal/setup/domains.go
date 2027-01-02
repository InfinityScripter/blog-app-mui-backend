package setup

// domains lists the parts of the API. Each function lives in the file with its name.
func (c *container) domains() []func() error {
	return []func() error{
		c.registerSystem,
		c.registerSettings,
		c.registerAudit,
		c.registerAuth,
		c.registerAccount,
		c.registerUsers,
		c.registerPosts,
		c.registerTranslation,
		c.registerChangelog,
		c.registerTimeline,
		c.registerNewsletter,
		c.registerFiles,
		c.registerBot,
		c.registerLlmstats,
		c.registerMetrics,
		c.registerFinance,
		c.registerDogs,
		c.registerBenchmarks,
	}
}
