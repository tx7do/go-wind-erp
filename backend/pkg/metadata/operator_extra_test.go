package metadata

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
)

type fakeHeader map[string]string

func (h fakeHeader) Get(key string) string { return h[key] }
func (h fakeHeader) Set(key, value string) { h[key] = value }
func (h fakeHeader) Add(key, value string) { h[key] = value }
func (h fakeHeader) Keys() []string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	return keys
}
func (h fakeHeader) Values(key string) []string {
	if v, ok := h[key]; ok {
		return []string{v}
	}
	return nil
}

func TestOperatorConstructors(t *testing.T) {
	sys := NewSystemOperator(7)
	assert.Equal(t, int64(0), sys.GetUserId())
	assert.Equal(t, int64(7), sys.GetTenantId())
	assert.Equal(t, identityV1.DataScope_ALL, sys.GetDataScope())

	svc := NewServiceOperator(99, 8)
	assert.Equal(t, int64(99), svc.GetUserId())
	assert.Equal(t, int64(8), svc.GetTenantId())
	assert.Equal(t, identityV1.DataScope_ALL, svc.GetDataScope())
}

func TestRequestHeaderRoundTripAndErrors(t *testing.T) {
	assert.ErrorIs(t, SetOperatorToRequestHeader(nil, NewSystemOperator(1)), ErrNilRequestHeader)
	_, err := GetOperatorFromRequestHeader(nil)
	assert.ErrorIs(t, err, ErrNilRequestHeader)

	hdr := fakeHeader{}
	_, err = GetOperatorFromRequestHeader(hdr)
	assert.ErrorIs(t, err, ErrNoOperatorHeader)

	hdr.Set(mdOperatorKey, "not-valid")
	_, err = GetOperatorFromRequestHeader(hdr)
	assert.ErrorIs(t, err, ErrInvalidOperator)

	require.NoError(t, SetOperatorToRequestHeader(hdr, NewUserOperator(5, 2, 3, identityV1.DataScope_SELF)))
	got, err := GetOperatorFromRequestHeader(hdr)
	require.NoError(t, err)
	assert.Equal(t, int64(5), got.GetUserId())
	assert.Equal(t, int64(2), got.GetTenantId())
	assert.Equal(t, int64(3), got.GetOrgUnitId())
}
