package skills

import (
	"os"
	"path/filepath"

	"github.com/ipfans/my-pi-package/settings"
)

// Dir returns .agents/skills under the user's home or the local project.
// It returns an empty string if the base directory cannot be determined.
func Dir(paths settings.Paths) string {
	base, resolve := paths.Home, os.UserHomeDir
	if paths.Local {
		base, resolve = paths.Cwd, os.Getwd
	}
	if base == "" {
		var err error
		base, err = resolve()
		if err != nil {
			return ""
		}
	}
	return filepath.Join(base, ".agents", "skills")
}
