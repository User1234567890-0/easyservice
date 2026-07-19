package easyservice

// Config contains EasyService settings.
type Config struct {
	Admin bool
}

var currentConfig Config

// SetConfig changes the global EasyService configuration.
func SetConfig(config Config) {
	currentConfig = config
}

// GetConfig returns the current configuration.
func GetConfig() Config {
	return currentConfig
}