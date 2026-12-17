package loader

import (
	"context"
	"testing"

	pb "github.com/opencharly/spec/proto"
)

// TestCLIMainRefusesCommandMode pins the command entry: the loader serves no user command word,
// so CLIMain refuses instead of returning success.
func TestCLIMainRefusesCommandMode(t *testing.T) {
	if code := CLIMain([]string{"list"}); code != 1 {
		t.Fatalf("CLIMain(code) = %d, want 1", code)
	}
}

// TestNewServerServesLoaderDescribe pins the pluginsgen entry value: NewServer() answers
// Describe with the loader:loader capability and the served schema.
func TestNewServerServesLoaderDescribe(t *testing.T) {
	caps, err := NewServer().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	found := false
	for _, c := range caps.GetProvided() {
		if c.GetClass() == "loader" && c.GetWord() == "loader" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Describe provided = %+v, want loader:loader", caps.GetProvided())
	}
	if caps.GetSchemaCue() == "" {
		t.Fatal("Describe served an empty schema")
	}
}
