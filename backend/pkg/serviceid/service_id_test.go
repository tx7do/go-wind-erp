package serviceid

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewDiscoveryName_Services(t *testing.T) {
	assert.Equal(t, "gowind-erp/admin-service", NewDiscoveryName(AdminService))
	assert.Equal(t, "gowind-erp/app-service", NewDiscoveryName(AppService))
	assert.Equal(t, "gowind-erp/core-service", NewDiscoveryName(CoreService))
	assert.Equal(t, "gowind-erp/dtm-service", NewDiscoveryName(DTMService))
}

func TestNewDiscoveryName_UsesProjectPrefix(t *testing.T) {
	got := NewDiscoveryName("foo")
	assert.Equal(t, "gowind-erp/foo", got)
	assert.True(t, len(got) > len(ProjectName)+1)
}

func TestMakeDiscoveryAddress(t *testing.T) {
	assert.Equal(t, "discovery:///admin-service", MakeDiscoveryAddress(AdminService))
	assert.Equal(t, "discovery:///dtm-service", DtmServiceAddress)
}

func TestProjectNameConstant(t *testing.T) {
	assert.Equal(t, "gowind-erp", ProjectName)
}
