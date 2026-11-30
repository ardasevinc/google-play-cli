//go:build !darwin || !cgo

package keystore

func DefaultKeyring() KeyringAPI {
	return realKeyring{}
}
