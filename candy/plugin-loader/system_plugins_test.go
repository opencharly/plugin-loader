package loader

import (
	"reflect"
	"testing"

	"github.com/opencharly/sdk/loaderkit"
)

// TestSystemPluginsForwardsTheOneReader: the loader answers the seam with exactly what the one
// reader returns on this host, error included, so core and the reader never disagree.
func TestSystemPluginsForwardsTheOneReader(t *testing.T) {
	want, wantErr := loaderkit.SystemPlugins()
	got, gotErr := (&server{}).SystemPlugins()
	if (gotErr == nil) != (wantErr == nil) || !reflect.DeepEqual(got, want) {
		t.Fatalf("SystemPlugins = %v, %v; the reader gives %v, %v", got, gotErr, want, wantErr)
	}
}
