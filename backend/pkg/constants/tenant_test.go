package constants

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestUserTenantRelationTypeValues 钉死关系类型枚举值。
func TestUserTenantRelationTypeValues(t *testing.T) {
	assert.EqualValues(t, 0, UserTenantRelationNone)
	assert.EqualValues(t, 1, UserTenantRelationOneToOne)
	assert.EqualValues(t, 2, UserTenantRelationOneToMany)
}

// TestDefaultTenantRelationConfig 钉死默认租户配置：
// 用户-租户一对一关联 + 租户模式启用。
func TestDefaultTenantRelationConfig(t *testing.T) {
	assert.Equal(t, UserTenantRelationOneToOne, DefaultUserTenantRelationType,
		"默认用户-租户关系必须是一对一；改动意味着数据模型语义变化")
	assert.True(t, IsTenantModeEnabled,
		"租户模式默认必须启用（IsTenantModeEnabled 为 false 会旁路租户隔离闸门）")
}
