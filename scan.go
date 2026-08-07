package main

import (
	"debug/elf"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Binary is one ELF file and the shared objects it requests.
type Binary struct {
	Path     string            `json:"path"`
	Needed   []string          `json:"needed"`
	Missing  []string          `json:"missing"`
	Packages map[string]string `json:"packages,omitempty"`
}

// buildReport scans every root, applies the filters, and optionally annotates.
func buildReport(opts options) ([]Binary, error) {
	var report []Binary
	for _, root := range opts.roots {
		entries, err := scanTree(root, opts.libDirs)
		if err != nil {
			return nil, err
		}
		report = append(report, entries...)
	}
	if opts.missingOnly {
		report = filterMissing(report)
	}
	if opts.catalogURL != "" && len(report) > 0 {
		catalog, err := fetchCatalog(opts.catalogURL)
		if err != nil {
			return nil, err
		}
		annotate(report, catalog)
	}
	return report, nil
}

// scanTree walks root and returns an entry for every readable ELF file.
func scanTree(root string, libDirs []string) ([]Binary, error) {
	var out []Binary
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		binary, err := inspect(path, libDirs)
		if err != nil {
			return nil
		}
		out = append(out, binary)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// inspect reads DT_NEEDED entries and checks each one against the search dirs.
func inspect(path string, libDirs []string) (Binary, error) {
	file, err := elf.Open(path)
	if err != nil {
		return Binary{}, err
	}
	defer file.Close()

	needed, err := file.ImportedLibraries()
	if err != nil {
		return Binary{}, err
	}
	sort.Strings(needed)
	return Binary{Path: path, Needed: needed, Missing: missingLibs(needed, libDirs)}, nil
}

// missingLibs returns the sonames that no search directory can satisfy.
func missingLibs(needed, libDirs []string) []string {
	missing := make([]string, 0, len(needed))
	for _, name := range needed {
		if !resolve(name, libDirs) {
			missing = append(missing, name)
		}
	}
	return missing
}

// resolve reports whether name exists as an absolute path or under a search dir.
func resolve(name string, libDirs []string) bool {
	if filepath.IsAbs(name) {
		_, err := os.Stat(name)
		return err == nil
	}
	for _, dir := range libDirs {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}
	return false
}

// filterMissing keeps only binaries with at least one unresolved library.
func filterMissing(report []Binary) []Binary {
	kept := make([]Binary, 0, len(report))
	for _, entry := range report {
		if len(entry.Missing) > 0 {
			kept = append(kept, entry)
		}
	}
	return kept
}

// annotate fills in package names for missing sonames known to the catalog.
func annotate(report []Binary, catalog Catalog) {
	for i := range report {
		if len(report[i].Missing) == 0 {
			continue
		}
		packages := make(map[string]string, len(report[i].Missing))
		for _, name := range report[i].Missing {
			if pkg, ok := catalog[name]; ok {
				packages[name] = pkg
			}
		}
		if len(packages) > 0 {
			report[i].Packages = packages
		}
	}
}
