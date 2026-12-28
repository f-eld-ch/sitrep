// Package gen holds code generated from the protobuf definitions in api/proto.
//
// Regenerate with `go generate ./internal/gen/...`. The tool versions are pinned in the
// directive below, so no developer tool needs to be installed.
package gen

//go:generate sh -c "cd ../../api/proto && go run github.com/bufbuild/buf/cmd/buf@v1.75.0 generate"
