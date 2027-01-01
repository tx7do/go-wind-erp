package metadata

import (
	"context"
	"testing"

	kmeta "github.com/go-kratos/kratos/v2/metadata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
)

func TestContextRoundTripAndErrors(t *testing.T) {
	_, err := FromServerContext(context.Background())
	assert.ErrorIs(t, err, ErrNoMetadata)

	_, err = FromClientContext(context.Background())
	assert.ErrorIs(t, err, ErrNoMetadata)

	// Empty metadata -> ErrNoOperatorHeader
	emptyCtx := kmeta.NewServerContext(context.Background(), kmeta.New())
	_, err = FromServerContext(emptyCtx)
	assert.ErrorIs(t, err, ErrNoOperatorHeader)

	// Corrupted header -> ErrInvalidOperator
	badCtx := kmeta.NewServerContext(context.Background(), kmeta.Metadata{mdOperatorKey: []string{"!!!invalid!!!"}})
	_, err = FromServerContext(badCtx)
	assert.ErrorIs(t, err, ErrInvalidOperator)

	// Valid round-trip preserves existing server metadata keys
	base := kmeta.NewServerContext(context.Background(), kmeta.Metadata{"x-custom": []string{"v1"}})
	op := NewUserOperator(12, 3, 4, identityV1.DataScope_SELF)
	ctx, err := NewContext(base, op)
	require.NoError(t, err)

	md, ok := kmeta.FromServerContext(ctx)
	require.True(t, ok)
	assert.Equal(t, "v1", md.Get("x-custom"))

	gotServer, err := FromServerContext(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(12), gotServer.GetUserId())
	assert.Equal(t, int64(3), gotServer.GetTenantId())
	assert.Equal(t, int64(4), gotServer.GetOrgUnitId())

	// Client context falls back to server context automatically
	gotClient, err := FromClientContext(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(12), gotClient.GetUserId())
}

func TestEncodeDecodeErrors(t *testing.T) {
	_, err := EncodeOperatorMetadata(nil)
	assert.ErrorIs(t, err, ErrNilOperatorMetadata)

	_, err = DecodeOperatorMetadata("")
	assert.ErrorIs(t, err, ErrEmptyOperatorMetadataString)

	_, err = DecodeOperatorMetadata("not-base64$$$")
	assert.Error(t, err)
}
