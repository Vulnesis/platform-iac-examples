// Command validate checks every YAML document under the given directories
// against the config-schemas release this module pins, the same schemas the
// server validates with. It exits non-zero on the first file that has an
// invalid document, after reporting every problem.
//
//	go run ./tools/validate yaml
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	configschemas "github.com/vulnetix/config-schemas"
)

func main() {
	v, err := configschemas.NewValidator()
	if err != nil {
		fmt.Fprintln(os.Stderr, "validate:", err)
		os.Exit(2)
	}
	var files []string
	for _, dir := range os.Args[1:] {
		m, _ := filepath.Glob(filepath.Join(dir, "*.yaml"))
		files = append(files, m...)
	}
	sort.Strings(files)
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "validate: no YAML files")
		os.Exit(2)
	}
	bad := 0
	for _, f := range files {
		r, err := os.Open(f)
		if err != nil {
			fmt.Printf("%s: %v\n", f, err)
			bad++
			continue
		}
		docs, err := configschemas.Decode(r)
		r.Close()
		if err != nil {
			fmt.Printf("%s: %v\n", f, err)
			bad++
			continue
		}
		for _, d := range docs {
			if err := v.Validate(d); err != nil {
				fmt.Printf("%s: %s/%s: %v\n", f, d.Kind, d.Name, err)
				bad++
			}
		}
	}
	fmt.Printf("%d files, %d invalid\n", len(files), bad)
	if bad > 0 {
		os.Exit(1)
	}
}
