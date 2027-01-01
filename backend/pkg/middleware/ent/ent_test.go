package ent

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/encoding"
	_ "github.com/go-kratos/kratos/v2/encoding/proto"
	kmeta "github.com/go-kratos/kratos/v2/metadata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"

	"github.com/tx7do/go-crud/viewer"

	authenticationV1 "go-wind-erp/api/gen/go/authentication/service/v1"
)

const operatorMetadataHeader = "x-md-global-operator"

func withOperatorMetadata(t *testing.T, base context.Context, op *authenticationV1.OperatorMetadata) context.Context {
	t.Helper()
	codec := encoding.GetCodec("proto")
	require.NotNil(t, codec)
	b, err := codec.Marshal(op)
	require.NoError(t, err)
	return kmeta.NewServerContext(base, kmeta.Metadata{
		operatorMetadataHeader: []string{base64.RawStdEncoding.EncodeToString(b)},
	})
}

type stubTenantResolver struct {
	tid int64
	err error
}

func (s stubTenantResolver) ResolveTenantIDByDomain(_ context.Context, _ string) (int64, error) {
	return s.tid, s.err
}

func TestServer_AnonymousSystemViewerFallback(t *testing.T) {
	mw := Server()
	var gotViewer viewer.Context
	h := mw(func(ctx context.Context, req any) (any, error) {
		v, ok := viewer.FromContext(ctx)
		require.True(t, ok)
		gotViewer = v
		return "ok", nil
	})

	resp, err := h(context.Background(), nil)
	require.NoError(t, err)
	assert.Equal(t, "ok", resp)
	require.NotNil(t, gotViewer)
	assert.True(t, gotViewer.IsSystemContext())
}

func TestServer_AnonymousWithResolverFailClosed(t *testing.T) {
	mw := Server(WithTenantResolver(stubTenantResolver{tid: 0, err: errors.New("not found")}))
	var gotViewer viewer.Context
	h := mw(func(ctx context.Context, req any) (any, error) {
		v, ok := viewer.FromContext(ctx)
		require.True(t, ok)
		gotViewer = v
		return "ok", nil
	})

	_, err := h(context.Background(), nil)
	require.NoError(t, err)
	require.NotNil(t, gotViewer)
	assert.False(t, gotViewer.IsSystemContext())
}

func TestServer_InjectsUserContextAndTraceID(t *testing.T) {
	traceID, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	require.NoError(t, err)
	spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
		TraceFlags: trace.FlagsSampled,
	})
	base := trace.ContextWithSpanContext(context.Background(), spanCtx)

	op := &authenticationV1.OperatorMetadata{
		UserId:    42,
		TenantId:  7,
		OrgUnitId: 9,
	}
	ctx := withOperatorMetadata(t, base, op)

	mw := Server()
	var gotViewer viewer.Context
	h := mw(func(ctx context.Context, req any) (any, error) {
		v, ok := viewer.FromContext(ctx)
		require.True(t, ok)
		gotViewer = v
		return "ok", nil
	})

	_, err = h(ctx, nil)
	require.NoError(t, err)
	require.NotNil(t, gotViewer)
	assert.Equal(t, int64(42), gotViewer.UserID())
	assert.Equal(t, int64(7), gotViewer.TenantID())
	assert.Equal(t, int64(9), gotViewer.OrgUnitID())
	assert.Equal(t, traceID.String(), gotViewer.TraceID())
}
