//go:build !darwin || !cgo

package keystore

import "github.com/zalando/go-keyring"

func DefaultKeyring() KeyringAPI {
	return realKeyring{}
}

type realKeyring struct{}

func (realKeyring) Set(service, user, password string) error {
	return keyring.Set(service, user, password)
}

func (realKeyring) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}

func (realKeyring) Delete(service, user string) error {
	return keyring.Delete(service, user)
}
