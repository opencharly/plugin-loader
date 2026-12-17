package loader

// Shared test fixture helper for this package's relocated loader tests
// (mirrors charly's own candy_test_helpers_test.go testCandy — R3, one copy
// per module since each plugin candy is its own Go module).

import (
	"github.com/opencharly/sdk/deploykit"
	"github.com/opencharly/spec/spec"
)

func testCandy(name string, m spec.CandyModel, v spec.CandyView) spec.CandyReader {
	m.Name = name
	v.Name = name
	return deploykit.NewSpecCandyModel(m, v)
}
