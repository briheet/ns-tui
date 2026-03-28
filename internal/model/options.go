package model

type Option interface {
	apply(*options)
}

type options struct {
	// People can have various theme while starting it up
	theme string
}

type themeOption string

func WithNewTheme(theme string) Option {
	return themeOption(theme)
}

func (t themeOption) apply(opts *options) {
	opts.theme = string(t)
}
