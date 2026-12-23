package config

import "os"

func chmodPrivateDirectory(root *os.Root) error {
	return root.Chmod(".", 0o700)
}
