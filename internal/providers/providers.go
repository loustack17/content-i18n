// Package providers creates machine translation providers by name.
package providers

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/loustack17/content-i18n/internal/providers/deepl"
	"github.com/loustack17/content-i18n/internal/providers/google"
	"github.com/loustack17/content-i18n/internal/translator"
)

// Named is a provider and its name in the config.
type Named struct {
	Name string
	translator.Provider
}

// registry is in the order used when the config names no provider.
var registry = []struct {
	name string
	open func() (translator.Provider, error)
}{
	{"deepl", func() (translator.Provider, error) { return deepl.New() }},
	{"google", func() (translator.Provider, error) { return google.New() }},
}

// Names returns the name of every provider.
func Names() []string {
	names := make([]string, len(registry))
	for i, r := range registry {
		names[i] = r.name
	}
	return names
}

// Open creates the named providers. One that is not configured is reported as a
// warning as long as another one is available.
func Open(names []string) ([]Named, []string, error) {
	var opened []Named
	var warnings []string
	for _, name := range names {
		provider, err := open(name)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s unavailable: %v", name, err))
			continue
		}
		opened = append(opened, Named{Name: name, Provider: provider})
	}
	if len(opened) == 0 {
		return nil, nil, errors.New(strings.Join(warnings, "; "))
	}
	return opened, warnings, nil
}

func open(name string) (translator.Provider, error) {
	for _, r := range registry {
		if r.name == name {
			return r.open()
		}
	}
	return nil, errors.New("unknown provider")
}

// Close releases the providers that hold a connection.
func Close(opened []Named) {
	for _, p := range opened {
		if closer, ok := p.Provider.(io.Closer); ok {
			closer.Close()
		}
	}
}
