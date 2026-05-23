package piece

import "fmt"

var registry = map[string]Piece{}

// canonicalOrder defines generation sequence; foundation always first, makefile always last.
var canonicalOrder = []string{
	"foundation",
	"routing",
	"database",
	"auth",
	"logging",
	"errorhandling",
	"cfgmgmt",
	"testing",
	"docker",
	"cicd",
	"linting",
	"security",
	"makefile",
}

// Register adds a piece to the global registry. Called from each piece package's init().
func Register(p Piece) {
	registry[p.Name()] = p
}

// Get returns a piece by name.
func Get(name string) (Piece, bool) {
	p, ok := registry[name]
	return p, ok
}

// All returns all known piece names in canonical order.
func All() []string {
	out := make([]string, 0, len(canonicalOrder))
	for _, name := range canonicalOrder {
		if _, ok := registry[name]; ok {
			out = append(out, name)
		}
	}
	return out
}

// Ordered filters the requested pieces list down to canonical order,
// always prepending "foundation" if not already present.
func Ordered(requested []string) ([]Piece, error) {
	set := make(map[string]bool, len(requested))
	for _, r := range requested {
		set[r] = true
	}
	// foundation is always included
	set["foundation"] = true

	var out []Piece
	for _, name := range canonicalOrder {
		if !set[name] {
			continue
		}
		p, ok := registry[name]
		if !ok {
			return nil, fmt.Errorf("piece %q is not registered", name)
		}
		out = append(out, p)
	}
	return out, nil
}
