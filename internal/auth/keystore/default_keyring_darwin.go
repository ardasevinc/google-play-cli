//go:build darwin && cgo

package keystore

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/keybase/go-keychain"
	"github.com/zalando/go-keyring"
)

const legacyBase64Prefix = "go-keyring-base64:"
const legacyHexPrefix = "go-keyring-encoded:"

type macKeyring struct{}

func DefaultKeyring() KeyringAPI {
	return macKeyring{}
}

func genericPassword(service, user string) keychain.Item {
	item := keychain.NewItem()
	item.SetSecClass(keychain.SecClassGenericPassword)
	item.SetService(service)
	item.SetAccount(user)
	return item
}

func (macKeyring) Set(service, user, password string) error {
	item := genericPassword(service, user)
	data := []byte(legacyBase64Prefix + base64.StdEncoding.EncodeToString([]byte(password)))
	item.SetData(data)
	if err := keychain.AddItem(item); !errors.Is(err, keychain.ErrorDuplicateItem) {
		return err
	}
	update := keychain.NewItem()
	update.SetData(data)
	return keychain.UpdateItem(genericPassword(service, user), update)
}

func (macKeyring) Get(service, user string) (string, error) {
	item := genericPassword(service, user)
	item.SetMatchLimit(keychain.MatchLimitOne)
	item.SetReturnData(true)
	results, err := keychain.QueryItem(item)
	if err != nil {
		return "", normalizeMacKeychainError(err)
	}
	if len(results) == 0 {
		return "", keyring.ErrNotFound
	}
	return decodeMacKeychainPassword(string(results[0].Data))
}

func (macKeyring) Delete(service, user string) error {
	return normalizeMacKeychainError(keychain.DeleteItem(genericPassword(service, user)))
}

func normalizeMacKeychainError(err error) error {
	if errors.Is(err, keychain.ErrorItemNotFound) {
		return keyring.ErrNotFound
	}
	return err
}

func decodeMacKeychainPassword(raw string) (string, error) {
	if encoded, ok := strings.CutPrefix(raw, legacyBase64Prefix); ok {
		data, err := base64.StdEncoding.DecodeString(encoded)
		return string(data), err
	}
	if encoded, ok := strings.CutPrefix(raw, legacyHexPrefix); ok {
		data, err := hex.DecodeString(encoded)
		return string(data), err
	}
	return raw, nil
}
