package drawfile

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// files opens the files a Drawfile names, only inside its directory and the
// directories allowed on the command line (T-1). os.Root also refuses
// symbolic links that lead out.
type files struct {
	dirs  []string // absolute; the Drawfile's first
	roots []*os.Root
}

// maxParents bounds --allow-parents (T-1, D-10).
const maxParents = 8

// newFiles opens dir, the directory parents levels above it, and allow.
func newFiles(dir string, allow []string, parents int) (*files, error) {
	if parents < 0 || parents > maxParents {
		return nil, fmt.Errorf("--allow-parents: 0 to %d levels", maxParents)
	}
	dirs := []string{dir}
	if parents > 0 {
		up, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		for range parents {
			next := filepath.Dir(up)
			if next == up {
				return nil, fmt.Errorf("--allow-parents %d reaches the root of the file system", parents)
			}
			up = next
		}
		dirs = append(dirs, up)
	}
	f := &files{}
	for _, d := range append(dirs, allow...) {
		abs, err := filepath.Abs(d)
		if err != nil {
			return nil, err
		}
		root, err := os.OpenRoot(abs)
		if err != nil {
			f.close()
			return nil, err
		}
		f.dirs = append(f.dirs, abs)
		f.roots = append(f.roots, root)
	}
	return f, nil
}

func (f *files) close() {
	for _, r := range f.roots {
		_ = r.Close()
	}
}

// resolve gives the root that holds name, and name relative to it.
func (f *files) resolve(name string) (*os.Root, string, error) {
	abs := filepath.Clean(name)
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(f.dirs[0], name)
	}
	for i, dir := range f.dirs {
		rel, err := filepath.Rel(dir, abs)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return f.roots[i], rel, nil
		}
	}
	return nil, "", fmt.Errorf("%s is outside the Drawfile's directory (see --allow-paths and --allow-parents)", name)
}

func (f *files) open(name string) (io.ReadCloser, error) {
	root, rel, err := f.resolve(name)
	if err != nil {
		return nil, err
	}
	return root.Open(rel)
}

func (f *files) create(name string) (io.WriteCloser, error) {
	root, rel, err := f.resolve(name)
	if err != nil {
		return nil, err
	}
	return root.Create(rel)
}
