//go:build !windows

package savecodec

import "os"

func replaceFileAtomicPlatform(source, destination string) error {
	return os.Rename(source, destination)
}
