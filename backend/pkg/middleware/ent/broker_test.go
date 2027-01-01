package ent

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/kratos-transport/broker"
	"go.opentelemetry.io/otel/trace"

	appViewer "go-wind-erp/pkg/entgo/viewer"
)

type fakeBrokerEvent struct {
	broker.Event
	msg *broker.Message
}

func (e fakeBrokerEvent) Topic() string          { return "test.topic" }
func (e fakeBrokerEvent) Message() *broker.Message { return e.msg }
func (e fakeBrokerEvent) Ack() error             { return nil }
func (e fakeBrokerEvent) Error() error           { return nil }
func (e fakeBrokerEvent) Raw() any               { return nil }

func TestPublishMiddleware(t *testing.T) {
	t.Run("no viewer passes through", func(t *testing.T) {
		msg := &broker.Message{Headers: broker.Headers{}}
		err := Publish()(func(_ context.Context, _ string, _ *broker.Message, _ ...broker.PublishOption) error {
			return nil
		})(context.Background(), "t", msg)
		require.NoError(t, err)
		assert.Empty(t, msg.Headers)
	})

	t.Run("system viewer sets headers and trace id", func(t *testing.T) {
		traceID, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
		require.NoError(t, err)
		spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
			TraceID:    traceID,
			SpanID:     trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
			TraceFlags: trace.FlagsSampled,
		})
		ctx := trace.ContextWithSpanContext(appViewer.NewSystemViewerContext(context.Background()), spanCtx)
		msg := &broker.Message{Headers: broker.Headers{}}
		err = Publish()(func(_ context.Context, _ string, _ *broker.Message, _ ...broker.PublishOption) error {
			return nil
		})(ctx, "t", msg)
		require.NoError(t, err)
		assert.Equal(t, "true", msg.GetHeader(SystemContextHeaderKey))
		assert.Equal(t, traceID.String(), msg.GetHeader(TraceIDHeaderKey))
	})
}

func TestSubscriberMiddleware(t *testing.T) {
	t.Run("empty headers passes through", func(t *testing.T) {
		evt := fakeBrokerEvent{msg: &broker.Message{Headers: broker.Headers{}}}
		err := Subscriber()(func(_ context.Context, _ broker.Event) error { return nil })(context.Background(), evt)
		require.NoError(t, err)
	})

	t.Run("system header injects system viewer", func(t *testing.T) {
		evt := fakeBrokerEvent{msg: &broker.Message{Headers: broker.Headers{SystemContextHeaderKey: "true"}}}
		var got viewer.Context
		err := Subscriber()(func(ctx context.Context, _ broker.Event) error {
			got, _ = viewer.FromContext(ctx)
			return nil
		})(context.Background(), evt)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.True(t, got.IsSystemContext())
	})
}
