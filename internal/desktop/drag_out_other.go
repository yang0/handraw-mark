//go:build !windows

package desktop

import "errors"

// StartNativeFileDrag is currently implemented natively on Windows via OLE DoDragDrop.
func StartNativeFileDrag(paths []string) (bool, error) {
	return false, errors.New("native external file drag is not yet supported on this OS")
}
