package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRegisterHelpers_Extra(t *testing.T) {
	if got := serviceLine("foo", "Foo", true); got != "\tfooService := service.NewFooService(ctx, fooRepo)" {
		t.Fatalf("unexpected repo serviceLine: %q", got)
	}
	if got := serviceLine("foo", "Foo", false); got != "\tfooService := service.NewFooService(ctx, fooServiceClient)" {
		t.Fatalf("unexpected client serviceLine: %q", got)
	}
	if got := routeAnchor("rest"); got == routeAnchor("grpc") {
		t.Fatalf("rest and grpc route anchors must differ")
	}

	tmp := filepath.Join(t.TempDir(), "wiring.go")
	if hasAnchor(tmp, "missing") {
		t.Fatalf("missing file should return false")
	}
	if err := os.WriteFile(tmp, []byte("// anchor\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !hasAnchor(tmp, "// anchor") {
		t.Fatalf("expected anchor to be found")
	}
}
