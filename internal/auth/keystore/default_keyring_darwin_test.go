//go:build darwin && cgo

package keystore

import "testing"

func TestMacKeychainReadsExistingCredentialEncodings(t *testing.T) {
	for _, stored := range []string{"credential", "go-keyring-base64:Y3JlZGVudGlhbA==", "go-keyring-encoded:63726564656e7469616c"} {
		got, err := decodeMacKeychainPassword(stored)
		if err != nil || got != "credential" {
			t.Fatalf("decode %q: got %q, %v", stored, got, err)
		}
	}
	if _, err := decodeMacKeychainPassword("go-keyring-base64:!"); err == nil {
		t.Fatal("invalid base64 credential was accepted")
	}
}
