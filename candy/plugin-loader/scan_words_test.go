package loader

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/opencharly/spec/spec"
)

// TestTheScannerSeamCarriesTheWords pins DESIGN D-PLUG-4 across the spec.CandyScanner seam charly
// core reaches: a scanned candy carries each word its manifest writes, with its line.
func TestTheScannerSeamCarriesTheWords(t *testing.T) {
	repo := t.TempDir()
	manifest := filepath.Join(repo, "charly.yml")
	body := "demo:\n    candy:\n        description: a candy\n        plan:\n            - run: install\n              package: {package: ripgrep}\n"
	if err := os.WriteFile(manifest, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &provider{}
	th := spec.Threaded{Kinds: map[string]bool{"candy": true}}
	const ref = "github.com/opencharly/layer-demo"
	got, err := p.ScanRemoteCandy(repo, ref, map[string]bool{ref: true}, func(path string) (*spec.Candy, []spec.WordUse, error) {
		return p.ParseCandyManifest(path, th, spec.CandyVocab{})
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []spec.WordUse{{Class: "kind", Word: "candy", Line: 2}, {Class: "verb", Word: "package", Line: 6}}
	if got[ref].Manifest != manifest || !reflect.DeepEqual(got[ref].Words, want) {
		t.Errorf("manifest = %q, words = %+v; want %q, %+v", got[ref].Manifest, got[ref].Words, manifest, want)
	}
}
