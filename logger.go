package srlog

import (
	"fmt"
	"github.com/nvx/go-rfid"
	prettyconsole "github.com/thessem/zap-prettyconsole"
	"go.uber.org/zap/exp/zapslog"
	"go.uber.org/zap/zapcore"
	"log/slog"
	"os"
	"time"
)

func InitLogger() {
	rfid.ErrorAttrs = errorAttrs
	rfid.DeferWrap = deferWrap

	logLevel := zapcore.InfoLevel

	if logLevelStr := os.Getenv("LOG_LEVEL"); logLevelStr != "" {
		newLevel, err := zapcore.ParseLevel(logLevelStr)
		if err != nil {
			fmt.Println("Invalid LOG_LEVEL environment variable value")
		} else {
			logLevel = newLevel
		}
	}

	ec := prettyconsole.NewEncoderConfig()
	ec.EncodeTime = prettyconsole.DefaultTimeEncoder(time.RFC3339)
	ec.CallerKey = "zap_caller"
	ec.FunctionKey = "zap_function"
	zapCore := zapcore.NewCore(
		prettyconsole.NewEncoder(ec),
		zapcore.Lock(os.Stdout),
		logLevel,
	)

	slog.SetLogLoggerLevel(slog.LevelInfo)

	slog.SetDefault(slog.New(zapslog.NewHandler(
		zapCore,
		zapslog.WithName(AppName),
		zapslog.AddStacktraceAt(slog.LevelError),
	)))
}
