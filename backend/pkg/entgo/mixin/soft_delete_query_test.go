package mixin

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSoftDeleteQueryInterceptors(t *testing.T) {
	m := SoftDeleteQuery{}
	assert.Len(t, m.Interceptors(), 1)
}
