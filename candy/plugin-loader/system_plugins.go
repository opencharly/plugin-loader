package loader

import (
	"github.com/opencharly/sdk/loaderkit"
	"github.com/opencharly/spec/spec"
)

// SystemPlugins implements spec.ProjectLoader's system-root seam: the plugin declarations of the
// system configuration a native package installs, validated and independent of any project
// (D-PLUG-4, D-PLUG-5). It forwards to the one reader, loaderkit.SystemPlugins; core gives the
// entries their `system` provenance and walks them with the project's own declarations.
func (*server) SystemPlugins() (map[string]spec.PluginRef, error) {
	return loaderkit.SystemPlugins()
}
