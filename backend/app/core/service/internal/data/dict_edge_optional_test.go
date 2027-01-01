package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestDictSchema_OptionalEdges(t *testing.T) {
	ctx, _, ec := newTestSQLiteEnv(t)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "t1", identityV1.DataScope_ALL))

	// DictType must be creatable before any DictEntry exists.
	dt, err := ec.Client().DictType.Create().
		SetTenantID(1).
		SetTypeCode("OPTIONAL_EDGE_TEST").
		SetTypeName("可选边测试").
		Save(tCtx)
	require.NoError(t, err)
	assert.Greater(t, dt.ID, int64(0))

	// DictEntry must be creatable before any DictEntryI18n exists.
	de, err := ec.Client().DictEntry.Create().
		SetTenantID(1).
		SetDictTypeID(dt.ID).
		SetEntryValue("VAL_1").
		SetNumericValue(1).
		Save(tCtx)
	require.NoError(t, err)
	assert.Greater(t, de.ID, int64(0))
}
