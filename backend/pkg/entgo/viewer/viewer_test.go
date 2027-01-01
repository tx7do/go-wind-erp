package viewer

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-crud/viewer"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
)

func TestViewers(t *testing.T) {
	// UserViewer
	uv := NewUserViewer(10, 2, 3, "trace-1", identityV1.DataScope_ALL)
	assert.Equal(t, int64(10), uv.UserID())
	assert.Equal(t, int64(2), uv.TenantID())
	assert.Equal(t, int64(3), uv.OrgUnitID())
	assert.Equal(t, "trace-1", uv.TraceID())
	assert.Empty(t, uv.Permissions())
	assert.Empty(t, uv.Roles())
	assert.Len(t, uv.DataScope(), 1)
	assert.False(t, uv.HasPermission("read", "user"))
	assert.False(t, uv.IsPlatformContext())
	assert.True(t, uv.IsTenantContext())
	assert.False(t, uv.IsSystemContext())
	assert.False(t, uv.ShouldAudit())

	uv2 := NewUserViewerWithDataScopes(1, 0, 0, "t2", []viewer.DataScope{{ScopeType: viewer.ScopeTypeSelf}})
	assert.True(t, uv2.IsPlatformContext())
	assert.False(t, uv2.IsTenantContext())
	assert.Equal(t, viewer.ScopeTypeSelf, uv2.DataScope()[0].ScopeType)

	assert.Equal(t, viewer.ScopeTypeAll, ConvertDataScope(identityV1.DataScope_ALL).ScopeType)
	assert.Equal(t, viewer.ScopeTypeUnit, ConvertDataScope(identityV1.DataScope_UNIT_ONLY).ScopeType)
	assert.Equal(t, viewer.ScopeTypeUnit, ConvertDataScope(identityV1.DataScope_UNIT_AND_CHILD).ScopeType)
	assert.Equal(t, viewer.ScopeTypeSelf, ConvertDataScope(identityV1.DataScope_SELF).ScopeType)
	assert.Equal(t, viewer.ScopeTypeNone, ConvertDataScope(identityV1.DataScope_DATA_SCOPE_UNSPECIFIED).ScopeType)

	// SystemViewer
	svCtx := NewSystemViewerContext(context.Background())
	sv, ok := viewer.FromContext(svCtx)
	assert.True(t, ok)
	assert.Equal(t, int64(0), sv.UserID())
	assert.Equal(t, int64(0), sv.TenantID())
	assert.Equal(t, int64(0), sv.OrgUnitID())
	assert.Empty(t, sv.Permissions())
	assert.Empty(t, sv.Roles())
	assert.Empty(t, sv.DataScope())
	assert.Empty(t, sv.TraceID())
	assert.True(t, sv.HasPermission("any", "any"))
	assert.True(t, sv.IsPlatformContext())
	assert.False(t, sv.IsTenantContext())
	assert.True(t, sv.IsSystemContext())
	assert.False(t, sv.ShouldAudit())

	// AnonymousTenantViewer
	avCtx := NewAnonymousTenantViewerContext(context.Background(), 7, "anon-trace")
	av, ok := viewer.FromContext(avCtx)
	assert.True(t, ok)
	assert.Equal(t, int64(0), av.UserID())
	assert.Equal(t, int64(7), av.TenantID())
	assert.Equal(t, int64(0), av.OrgUnitID())
	assert.Empty(t, av.Permissions())
	assert.Empty(t, av.Roles())
	assert.Empty(t, av.DataScope())
	assert.Equal(t, "anon-trace", av.TraceID())
	assert.False(t, av.HasPermission("read", "x"))
	assert.False(t, av.IsPlatformContext())
	assert.True(t, av.IsTenantContext())
	assert.False(t, av.IsSystemContext())
	assert.False(t, av.ShouldAudit())
}
