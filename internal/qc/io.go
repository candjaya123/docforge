package qc

import "docforge/internal/platform"

func osRead(root, kind string) ([]byte, error) {
	return platform.Read(root, kind)
}
