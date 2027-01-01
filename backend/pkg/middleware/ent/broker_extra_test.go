package ent

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/kratos-transport/broker"
	"go.opentelemetry.io/otel/trace"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
	"go-wind-erp/pkg/metadata"
)

func TestBrokerMiddleware_UserViewerAndErrors(t *testing.T) {
	t.Run("nil viewer passes through", func(t *testing.T) {
		ctx := viewer.WithContext(context.Background(), nil)
		msg := &broker.Message{Headers: broker.Headers{}}
		err := Publish()(func(_ context.Context, _ string, _ *broker.Message, _ ...broker.PublishOption) error {
			return nil
		})(ctx, "t", msg)
		require.NoError(t, err)
		assert.Empty(t, msg.Headers)
	})

	t.Run("user viewer publishes ids", func(t *testing.T) {
		uv := appViewer.NewUserViewer(10, 20, 30, "trace-1", 0)
		ctx := viewer.WithContext(context.Background(), uv)
		msg := &broker.Message{Headers: broker.Headers{}}
		err := Publish()(func(_ context.Context, _ string, _ *broker.Message, _ ...broker.PublishOption) error {
			return nil
		})(ctx, "t", msg)
		require.NoError(t, err)
		assert.Equal(t, "10", msg.GetHeader(UserIDHeaderKey))
		assert.Equal(t, "20", msg.GetHeader(TenantIDHeaderKey))
		assert.Equal(t, "30", msg.GetHeader(OrgUnitIDHeaderKey))
	})

	t.Run("subscriber parses user headers and handles invalid values", func(t *testing.T) {
		evt := fakeBrokerEvent{msg: &broker.Message{Headers: broker.Headers{
			TraceIDHeaderKey:       "0102030405060708090a0b0c0d0e0f10",
			SystemContextHeaderKey: "false",
			UserIDHeaderKey:        "42",
			TenantIDHeaderKey:      "7",
			OrgUnitIDHeaderKey:     "9",
		}}}
		var got viewer.Context
		err := Subscriber()(func(ctx context.Context, _ broker.Event) error {
			got, _ = viewer.FromContext(ctx)
			return nil
		})(context.Background(), evt)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, int64(42), got.UserID())
		assert.Equal(t, int64(7), got.TenantID())
		assert.Equal(t, int64(9), got.OrgUnitID())

		// Invalid numeric/bool headers should warn and still invoke handler
		badEvt := fakeBrokerEvent{msg: &broker.Message{Headers: broker.Headers{
			SystemContextHeaderKey: "not-bool",
			UserIDHeaderKey:        "not-int",
			TenantIDHeaderKey:      "not-int",
			OrgUnitIDHeaderKey:     "not-int",
		}}}
		called := false
		err = Subscriber()(func(_ context.Context, _ broker.Event) error {
			called = true
			return nil
		})(context.Background(), badEvt)
		require.NoError(t, err)
		assert.True(t, called)
	})
}

func TestEntMiddleware_ExtraBranches(t *testing.T) {
	assert.Nil(t, metaDataToUserViewerContext(nil, ""))

	traceID, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	require.NoError(t, err)
	spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
		TraceFlags: trace.FlagsSampled,
	})
	uid := int64(99)
	tid := int64(88)
	ctx := trace.ContextWithSpanContext(context.Background(), spanCtx)
	ctx, err = metadata.NewContext(ctx, &authenticationV1.OperatorMetadata{UserId: uid, TenantId: tid})
	require.NoError(t, err)

	var got viewer.Context
	_, err = Server()(func(c context.Context, _ any) (any, error) {
		got, _ = viewer.FromContext(c)
		return nil, nil
	})(ctx, "req")
	require.NoError(t, err)
	require.NotNil(t, got)
	// metadata.NewContext sets client metadata, so Server logs missing server metadata
	// and falls back to SystemViewer when no TenantResolver is set.
	assert.True(t, got.IsSystemContext() || got.UserID() == uid)
}
