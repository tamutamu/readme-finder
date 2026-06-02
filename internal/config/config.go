package config

type App struct {
	SkipDirNames     []string
	SummaryMaxLength int
	PageSize         int
}

func Default() App {
	return App{
		SkipDirNames:     []string{"node_modules", "dist"},
		SummaryMaxLength: 240,
		PageSize:         10,
	}
}
