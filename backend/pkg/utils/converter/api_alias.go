package converter

import (
	gconverter "github.com/tx7do/go-utils/converter"
)

// ApiPermissionConverter aliases the upstream converter extracted to
// github.com/tx7do/go-utils/converter.
type ApiPermissionConverter = gconverter.ApiPermissionConverter

// NewApiPermissionConverter delegates to github.com/tx7do/go-utils/converter.
func NewApiPermissionConverter() *ApiPermissionConverter {
	return gconverter.NewApiPermissionConverter()
}
