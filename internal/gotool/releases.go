package gotool

import (
	"fmt"
	"slices"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

// releasesToPseudo lists the requires of the go.mod before that are on a release and that the
// go.mod after has on a pseudo-version (an untagged commit), as skip reason parts, sorted by
// module path; nil when none. Requires that were pseudo-versions already, that after adds or
// drops, and replace directives do not count.
func releasesToPseudo(before, after []byte) ([]string, error) {
	b, err := modfile.ParseLax("go.mod", before, nil)
	if err != nil {
		return nil, err
	}
	a, err := modfile.ParseLax("go.mod", after, nil)
	if err != nil {
		return nil, err
	}
	released := make(map[string]string, len(b.Require))
	for _, r := range b.Require {
		if !module.IsPseudoVersion(r.Mod.Version) {
			released[r.Mod.Path] = r.Mod.Version
		}
	}
	var parts []string
	for _, r := range a.Require {
		if old, ok := released[r.Mod.Path]; ok && module.IsPseudoVersion(r.Mod.Version) {
			parts = append(parts, fmt.Sprintf("moves %s from %s to pseudo-version %s", r.Mod.Path, old, r.Mod.Version))
		}
	}
	slices.Sort(parts)
	return parts, nil
}
