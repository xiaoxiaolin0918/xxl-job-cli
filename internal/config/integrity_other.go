//go:build !windows

package config

func processIntegrityLevel() (uint32, bool) { return 0, false }

func objectIntegrityLevel(string) (uint32, bool) { return 0, false }
