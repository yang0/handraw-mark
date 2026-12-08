//go:build !windows

package targets

func ListWindows() ([]WindowInfo, error) {
	return nil, nil
}
