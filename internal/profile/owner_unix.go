//go:build unix

package profile

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// checkOwned requires that every entry under root, root included, belongs
// to the user of this process, is a directory or a regular file, and that
// no regular file has a second hard link. A kept profile whose mode was
// wide for a while could otherwise hold a file of another user, which bw
// would fill with the tokens of the login (second review of 6 December
// 2026, finding S1). The walk does not follow links.
func checkOwned(root string) error {
	uid := uint32(os.Getuid())
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		switch {
		case !ok:
			return fmt.Errorf("%w: %s", ErrForeignEntry, path)
		case uint32(st.Uid) != uid:
			return fmt.Errorf("%w: %s", ErrForeignEntry, path)
		case info.IsDir():
			return nil
		case !info.Mode().IsRegular(), st.Nlink != 1:
			return fmt.Errorf("%w: %s", ErrForeignEntry, path)
		}
		return nil
	})
}
