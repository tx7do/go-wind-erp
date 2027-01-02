package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	"go-wind-erp/app/core/service/internal/data/ent/role"
	"go-wind-erp/pkg/constants"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func TestOSS_RoleTemplateAndMembership_Boost(t *testing.T) {
	ctx, bctx, ec := newTestSQLiteEnv(t)
	sysCtx := viewer.WithSystemContext(ctx)
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 2, 0, "t2", identityV1.DataScope_ALL))

	// ── RoleRepo: GetTemplateRoleTx & CreateTenantRoleFromTemplate ──
	roleRepo := NewRoleRepo(
		bctx, ec,
		NewRolePermissionRepo(bctx, ec),
		NewPermissionRepo(bctx, ec, NewPermissionApiRepo(bctx, ec), NewPermissionMenuRepo(bctx, ec), NewRolePermissionRepo(bctx, ec)),
		NewRoleMetadataRepo(bctx, ec),
		NewUserRoleRepo(bctx, ec),
	)

	// Seed protected platform template role
	tplCode := constants.TemplateRoleCodePrefix + constants.TenantAdminRoleCode
	tplRole, err := ec.Client().Role.Create().
		SetTenantID(0).
		SetName("Tenant Admin Template").
		SetCode(tplCode).
		SetStatus(role.StatusOn).
		SetIsProtected(true).
		Save(sysCtx)
	require.NoError(t, err)

	perm, err := ec.Client().Permission.Create().
		SetTenantID(0).
		SetName("All").
		SetCode("sys:all").
		Save(sysCtx)
	require.NoError(t, err)

	_, err = ec.Client().RolePermission.Create().
		SetTenantID(0).
		SetRoleID(tplRole.ID).
		SetPermissionID(perm.ID).
		Save(sysCtx)
	require.NoError(t, err)

	tx, err := ec.Client().Tx(sysCtx)
	require.NoError(t, err)
	_, err = roleRepo.GetTemplateRoleTx(sysCtx, tx, "")
	assert.Error(t, err)

	gotTpl, err := roleRepo.GetTemplateRoleTx(sysCtx, tx, constants.TenantAdminRoleCode)
	require.NoError(t, err)
	require.NotNil(t, gotTpl)
	assert.Equal(t, []int64{perm.ID}, gotTpl.Permissions)

	createdRole, err := roleRepo.CreateTenantRoleFromTemplate(sysCtx, tx, 2, 1)
	require.NoError(t, err)
	require.NotNil(t, createdRole)
	assert.Equal(t, int64(2), createdRole.GetTenantId())
	require.NoError(t, tx.Commit())

	// ── MembershipRepo: createMembership / upsertMembership / queryMembershipID ──
	memRepo := NewMembershipRepo(
		bctx, ec,
		NewMembershipRoleRepo(bctx, ec),
		NewMembershipPositionRepo(bctx, ec),
		NewMembershipOrgUnitRepo(bctx, ec),
	)

	tx2, err := ec.Client().Tx(tCtx)
	require.NoError(t, err)
	entMem, err := memRepo.createMembership(tCtx, tx2, &identityV1.Membership{
		TenantId: trans.Ptr(int64(2)),
		UserId:   trans.Ptr(int64(50)),
		RoleId:   trans.Ptr(createdRole.GetId()),
		Status:   identityV1.Membership_ACTIVE.Enum(),
	})
	require.NoError(t, err)
	require.NotNil(t, entMem)

	mid, err := memRepo.queryMembershipID(tCtx, tx2, 50)
	require.NoError(t, err)
	assert.Equal(t, entMem.ID, mid)

	// Without tenant scope returns error
	_, err = memRepo.queryMembershipID(sysCtx, tx2, 50)
	assert.Error(t, err)
	require.NoError(t, tx2.Commit())
}
