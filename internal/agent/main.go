package agent

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/glanceapp/agent/internal/install"
)

var buildVersion = "dev"
var isDevBuild = buildVersion == "dev"
var logLevel = os.Getenv("LOG_LEVEL")

var logDebug = func() bool {
	return logLevel == "debug" || (isDevBuild && logLevel == "")
}()

func Main() int {
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println(buildVersion)
		return 0
	}

	// slog's default handler floors at Info, so slog.Debug() calls elsewhere (e.g. the
	// sysinfo-collection error logging in server.go) were silently discarded even when
	// logDebug is true -- LOG_LEVEL=debug never actually produced any output. This raises
	// the default logger's own level to match what logDebug already gates on.
	if logDebug {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}

	options, err := parseCliOptions()
	if err != nil {
		fmt.Println(err)
		return 1
	}

	switch options.intent {
	case cliIntentServe:
		config, err := loadConfig(options.configPath)
		if err != nil {
			fmt.Println(err)
			return 1
		}

		if err := serve(config); err != nil {
			fmt.Println(err)
			return 1
		}
		return 0
	case cliIntentPrintSensors:
		return cliSensorsPrint()
	case cliIntentInstall:
		if err := install.Init(); err != nil {
			return 1
		}
	}

	return 0
}
