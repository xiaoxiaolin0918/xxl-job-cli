//go:build !windows

package config

import "os"

func replaceFile(dest, source string) error {
	return os.Rename(source, dest)
}
