package loader

import (
	"strings"
	"testing"

	"github.com/opencharly/spec/spec"
)

// TestUsedPluginsMarksTheServingPlugin: a written word marks the plugin that serves it; a plugin no
// word resolves to stays unused; the input closure keeps its order and fields.
func TestUsedPluginsMarksTheServingPlugin(t *testing.T) {
	closure := []spec.ClosurePlugin{
		{Word: "box", Repo: "github.com/opencharly/plugin-box", Release: "v1", Via: [][]spec.Name{{"box"}}, Provide: []spec.Key{"subcommand:box"}, Run: "binary"},
		{Word: "foo", Repo: "github.com/opencharly/plugin-foo", Release: "v1", Via: [][]spec.Name{{"box", "foo"}}, Provide: []spec.Key{"kind:foo"}, Run: "binary"},
	}
	docs := map[string][]spec.WordUse{"charly.yml": {{Class: "kind", Word: "foo", Line: 3}}}
	out, err := (&server{}).UsedPlugins(docs, closure)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || out[0].Word != "box" || out[0].Used || !out[1].Used {
		t.Fatalf("used = %+v", out)
	}
}

// TestUsedPluginsRefusesAnUnservedWord: a word no plugin of the closure serves is the walk's error
// at its document and line (D-VAL-16).
func TestUsedPluginsRefusesAnUnservedWord(t *testing.T) {
	docs := map[string][]spec.WordUse{"charly.yml": {{Class: "kind", Word: "bar", Line: 7}}}
	_, err := (&server{}).UsedPlugins(docs, nil)
	if err == nil || !strings.Contains(err.Error(), "charly.yml:7") || !strings.Contains(err.Error(), `"bar"`) {
		t.Fatalf("err = %v", err)
	}
}
