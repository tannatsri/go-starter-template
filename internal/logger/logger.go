package logger

import (
	"context"
	"go-template/internal/delivery/http/middlewear"
	"os"

	"github.com/rs/zerolog"
)

type Logger interface {
	Debug(ctx context.Context, msg string)
	Info(ctx context.Context, msg string)
	Warn(ctx context.Context, msg string)
	Error(ctx context.Context, msg string)
	Fatal(ctx context.Context, msg string)
}

type ZeroLogger struct {
	log zerolog.Logger
}

func New() Logger {

	zlog := zerolog.New(os.Stdout).
		With().
		Timestamp().
		Logger()

	return &ZeroLogger{
		log: zlog,
	}
}
func (l *ZeroLogger) enrich(
	ctx context.Context,
	event *zerolog.Event,
) *zerolog.Event {

	requestID := middlewear.GetRequestID(ctx)
	event.Str("request_id", requestID)

	return event
}

func (l *ZeroLogger) Debug(
	ctx context.Context,
	msg string,
) {
	l.enrich(ctx, l.log.Debug()).
		Msg(msg)
}

func (l *ZeroLogger) Info(
	ctx context.Context,
	msg string,
) {
	l.enrich(ctx, l.log.Info()).
		Msg(msg)
}

func (l *ZeroLogger) Warn(
	ctx context.Context,
	msg string,
) {
	l.enrich(ctx, l.log.Warn()).
		Msg(msg)
}

func (l *ZeroLogger) Error(
	ctx context.Context,
	msg string,
) {
	l.enrich(ctx, l.log.Error()).
		Msg(msg)
}

func (l *ZeroLogger) Fatal(
	ctx context.Context,
	msg string,
) {
	l.enrich(ctx, l.log.Fatal()).
		Msg(msg)
}
