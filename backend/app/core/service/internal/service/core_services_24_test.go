package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	identityV1 "go-wind-erp/api/gen/go/identity/service/v1"
	"go-wind-erp/app/core/service/internal/data"
	"go-wind-erp/pkg/task"
)

func TestCommunityCoreServices_Batch24_SmallGaps(t *testing.T) {
	ctx, bctx, ec := newCoreTestEnv(t)

	// TaskService.AsyncBackup
	taskSvc := NewTaskService(bctx, data.NewTaskRepo(bctx, ec), nil)
	assert.NoError(t, taskSvc.AsyncBackup("backup", &task.BackupTaskData{Name: "daily"}))

	// generateNumericCode
	code, err := generateNumericCode(6)
	require.NoError(t, err)
	assert.Len(t, code, 6)

	// UserService guards on DeleteAvatar / VerifyContact / BindContact without auth
	uSvc := &UserService{}
	_, err = uSvc.DeleteAvatar(ctx, nil)
	assert.Error(t, err)
	_, err = uSvc.VerifyContact(ctx, &identityV1.VerifyContactRequest{})
	assert.Error(t, err)
	_, err = uSvc.BindContact(ctx, &identityV1.BindContactRequest{})
	assert.Error(t, err)
}
