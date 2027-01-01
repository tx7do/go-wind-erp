package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterHelpersAndApply(t *testing.T) {
	assert.Equal(t, "DictEntry", pascal("dict_entry"))
	assert.Equal(t, "DictEntry", pascal("dictEntry"))
	assert.Equal(t, "Sprint", pascal("sprint"))
	assert.Equal(t, "", pascal(""))

	assert.Equal(t, "dictEntry", lowerName("DictEntry"))
	assert.Equal(t, "", lowerName(""))

	tmp := t.TempDir()
	srvDir := filepath.Join(tmp, "internal", "server")
	require.NoError(t, os.MkdirAll(srvDir, 0o755))

	grpcFile := filepath.Join(srvDir, "grpc_server.go")
	grpcContent := "package server\n// register:grpc-param\nfooV1.RegisterFooServiceServer(srv, fooService)\n"
	require.NoError(t, os.WriteFile(grpcFile, []byte(grpcContent), 0o644))

	found, flavor, err := findServerFile(tmp)
	require.NoError(t, err)
	assert.Equal(t, "grpc", flavor)
	assert.Equal(t, grpcFile, found)

	alias, err := detectRoutePkg(grpcFile)
	require.NoError(t, err)
	assert.Equal(t, "fooV1", alias)

	assert.True(t, hasAnchor(grpcFile, "// register:grpc-param"))
	assert.False(t, hasAnchor(grpcFile, "// missing"))
	assert.False(t, hasAnchor(filepath.Join(tmp, "nope.go"), "x"))

	// apply injection + idempotency + missing anchor error
	p := patch{
		path:    grpcFile,
		anchors: []string{"// register:grpc-param", "\tbarService *service.BarService,"},
		skipIf:  "barService *service.BarService",
	}
	require.NoError(t, apply(p))
	got, err := os.ReadFile(grpcFile)
	require.NoError(t, err)
	assert.Contains(t, string(got), "barService *service.BarService")
	// idempotent second call
	require.NoError(t, apply(p))

	// missing anchor
	err = apply(patch{path: grpcFile, anchors: []string{"// not-there", "line"}})
	assert.Error(t, err)

	// REST detection
	tmp2 := t.TempDir()
	srvDir2 := filepath.Join(tmp2, "internal", "server")
	require.NoError(t, os.MkdirAll(srvDir2, 0o755))
	restFile := filepath.Join(srvDir2, "rest_server.go")
	require.NoError(t, os.WriteFile(restFile, []byte("package server\r\n// register:rest-param\r\nbarV1.RegisterBarServiceHTTPServer(srv, s)\r\n"), 0o644))
	_, flavor2, err := findServerFile(tmp2)
	require.NoError(t, err)
	assert.Equal(t, "rest", flavor2)

	alias2, err := detectRoutePkg(restFile)
	require.NoError(t, err)
	assert.Equal(t, "barV1", alias2)

	// detectRoutePkg error on no alias
	noAlias := filepath.Join(tmp2, "empty.go")
	require.NoError(t, os.WriteFile(noAlias, []byte("package server\n"), 0o644))
	_, err = detectRoutePkg(noAlias)
	assert.Error(t, err)

	// findServerFile error when no anchor
	tmp3 := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(tmp3, "internal", "server"), 0o755))
	_, _, err = findServerFile(tmp3)
	assert.Error(t, err)

	assert.Equal(t, 1, indexOfAnchor([]string{"a", "  // x  ", "b"}, "// x"))
	assert.Equal(t, -1, indexOfAnchor([]string{"a", "b"}, "// missing"))
}
