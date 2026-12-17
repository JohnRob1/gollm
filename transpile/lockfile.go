package transpile

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

// Lockfile stores approved compile-time model resolutions so CI and teammates
// can transpile deterministically offline with --frozen (0 model calls).
//
// Format (one entry per line, sorted by key):
//
//	<key> = <selected>
type Lockfile struct {
	Entries map[string]string
}

func NewLockfile() *Lockfile {
	return &Lockfile{Entries: make(map[string]string)}
}

func ReadLockfile(path string) (*Lockfile, error) {
	lf := NewLockfile()
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return lf, nil
		}
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s:%d: invalid lockfile entry %q", path, lineNo, line)
		}
		lf.Entries[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return lf, nil
}

func (lf *Lockfile) Write(path string) error {
	keys := make([]string, 0, len(lf.Entries))
	for k := range lf.Entries {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var b strings.Builder
	b.WriteString("# gollm.lock — verified compile-time resolutions (0 model calls with --frozen)\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "%s = %s\n", k, lf.Entries[k])
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
