package service

// LogCrash records a fatal error to crash.log when config path is known.
func LogCrash(configPath, msg string) {
	if configPath == "" {
		return
	}
	AppendCrashLog(configPath, msg)
}
