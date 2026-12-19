package loader

import (
	"sort"

	"github.com/opencharly/sdk/loaderkit"
	"github.com/opencharly/spec/spec"
)

// UsedPlugins implements spec.ProjectLoader's word-walk seam: it judges the words the project's
// documents write against its plugin closure through the one walk (loaderkit.WalkWords, D-VAL-16,
// D-VAL-25) and returns the closure with each plugin's Used set. A plugin's Provide keys are the
// words it serves; it is the project's own declaration when one of its Via paths has one name; a
// plugin served from a working tree (D-REF-9) resolves to its override path. The walk's error, a
// word no plugin serves or one resolved at two releases, comes back as it is.
func (*server) UsedPlugins(docs map[string][]spec.WordUse, closure []spec.ClosurePlugin) ([]spec.ClosurePlugin, error) {
	resolved := func(p spec.ClosurePlugin) string {
		if p.Override != "" {
			return string(p.Override)
		}
		return string(p.Release)
	}
	plugins := make([]loaderkit.ClosurePlugin, len(closure))
	for i, p := range closure {
		words := make([]string, len(p.Provide))
		for j, k := range p.Provide {
			words[j] = string(k)
		}
		declared := false
		for _, via := range p.Via {
			if len(via) == 1 {
				declared = true
			}
		}
		plugins[i] = loaderkit.ClosurePlugin{Repo: string(p.Repo), Release: resolved(p), Declared: declared, Words: words}
	}
	names := make([]string, 0, len(docs))
	for n := range docs {
		names = append(names, n)
	}
	sort.Strings(names)
	written := make([]loaderkit.DocumentWords, len(names))
	for i, n := range names {
		written[i] = loaderkit.DocumentWords{Document: n, Words: docs[n]}
	}
	rows, err := loaderkit.WalkWords(written, plugins)
	if err != nil {
		return nil, err
	}
	served := map[string]bool{}
	for _, r := range rows {
		if r.ServedBy {
			served[r.Repo+"@"+r.Release] = true
		}
	}
	out := make([]spec.ClosurePlugin, len(closure))
	for i, p := range closure {
		p.Used = served[string(p.Repo)+"@"+resolved(p)]
		out[i] = p
	}
	return out, nil
}
