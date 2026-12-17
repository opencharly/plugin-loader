package loader

import (
	"context"
	"strings"
	"testing"

	"github.com/opencharly/spec/spec"
)

// TestRefsSeamsFailClosed pins the node-less refs boundary: the loader holds no authored
// #NodeInput identity, so refsSeams and the four ProjectLoader methods that call it refuse with
// the api:refs call row named rather than inventing an identity or sending a kind:refs request.
func TestRefsSeamsFailClosed(t *testing.T) {
	ctx := context.Background()
	srv := &server{}

	if _, err := refsSeams(ctx); err == nil || !strings.Contains(err.Error(), "api:refs") {
		t.Fatalf("refsSeams error = %v, want the api:refs refusal", err)
	}
	if _, err := srv.ResolveProjectRepo(ctx, "owner/repo@v1"); err == nil || !strings.Contains(err.Error(), "api:refs") {
		t.Fatalf("ResolveProjectRepo error = %v, want the api:refs refusal", err)
	}
	if _, _, err := srv.CanonicalRef(ctx, "@github.com/owner/repo:v1", t.TempDir()); err == nil || !strings.Contains(err.Error(), "api:refs") {
		t.Fatalf("CanonicalRef error = %v, want the api:refs refusal", err)
	}
	if _, err := srv.EnsureRepoDownloaded(ctx, "github.com/owner/repo", "v1"); err == nil || !strings.Contains(err.Error(), "api:refs") {
		t.Fatalf("EnsureRepoDownloaded error = %v, want the api:refs refusal", err)
	}
	if _, err := srv.CollectRemoteRefsOpts(ctx, &spec.Config{}, nil, spec.ResolveOpts{}); err == nil || !strings.Contains(err.Error(), "api:refs") {
		t.Fatalf("CollectRemoteRefsOpts error = %v, want the api:refs refusal", err)
	}
}
