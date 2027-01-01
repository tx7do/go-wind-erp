package logging

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"

	auditV1 "go-wind-erp/api/gen/go/audit/service/v1"
)

func TestApiAuditLogMiddleware_NameAndHash(t *testing.T) {
	mw := NewApiAuditLogMiddleware(&options{})
	assert.Equal(t, "ApiAuditLogMiddleware", mw.Name())
	assert.Equal(t, "", mw.hashLog(nil))

	log1 := &auditV1.ApiAuditLog{
		HttpMethod: trans.Ptr("GET"),
		Path:       trans.Ptr("/admin/v1/users"),
		LogHash:    trans.Ptr("ignored"),
		Signature:  []byte("ignored"),
	}
	h1 := mw.hashLog(log1)
	assert.Len(t, h1, 64)

	log2 := &auditV1.ApiAuditLog{
		HttpMethod: trans.Ptr("GET"),
		Path:       trans.Ptr("/admin/v1/users"),
	}
	assert.Equal(t, h1, mw.hashLog(log2))
}
