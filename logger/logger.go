package logger

import (
	"fmt"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func ConfigureLogger(logLevel string) {
	level, err := zerolog.ParseLevel(logLevel)
	if err != nil {
		level = zerolog.ErrorLevel
	}
	zerolog.SetGlobalLevel(level)

	log.Logger = zerolog.New(os.Stderr).
		With().
		Timestamp().
		Caller().
		Logger().Output(zerolog.ConsoleWriter{
		Out:             os.Stderr,
		NoColor:         false,
		TimeFormat:      time.RFC3339,
		FormatTimestamp: timeFormatter,
	})
}

func timeFormatter(i interface{}) string {
	t, ok := i.(string)
	if !ok {
		return "[no timestamp]"
	}
	parsedTime, err := time.Parse(time.RFC3339, t)
	if err != nil {
		return t
	}
	return fmt.Sprintf("\033[36m[%s]\033[0m", parsedTime.Format(time.RFC3339))
}
