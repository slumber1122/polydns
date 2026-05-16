package identity

import (
	"crypto/ecdsa"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

func TestSignAndVerify(t *testing.T) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate key: %v", err)
	}

	message := "test message"
	signature, err := SignMessage(message, privateKey)
	if err != nil {
		t.Fatalf("Failed to sign message: %v", err)
	}

	recoveredAddress, err := RecoverSigner(message, signature)
	if err != nil {
		t.Fatalf("Failed to recover signer: %v", err)
	}

	expectedAddress := GetAddress(privateKey)
	if recoveredAddress != expectedAddress {
		t.Errorf("Expected address %s, got %s", expectedAddress, recoveredAddress)
	}
}

func TestVerifyRejectsWrongMessage(t *testing.T) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate key: %v", err)
	}

	messageA := "message-A"
	messageB := "message-B"

	signature, err := SignMessage(messageA, privateKey)
	if err != nil {
		t.Fatalf("Failed to sign message: %v", err)
	}

	// Try to recover with wrong message
	recoveredAddress, err := RecoverSigner(messageB, signature)
	if err == nil {
		// If it doesn't error, the address should be different
		expectedAddress := GetAddress(privateKey)
		if recoveredAddress == expectedAddress {
			t.Error("Recovery should have failed or returned wrong address for different message")
		}
	}
	// Error is expected, so we don't fail the test
}

func TestBuildRegisterMessage(t *testing.T) {
	nodeName := "myserver"
	timestamp := int64(1706000000)
	expected := "polydns-register-myserver-1706000000"
	actual := BuildRegisterMessage(nodeName, timestamp)

	if actual != expected {
		t.Errorf("Expected %s, got %s", expected, actual)
	}
}

func TestLoadPrivateKey(t *testing.T) {
	// Generate a key
	privateKey1, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate key: %v", err)
	}

	// Export to hex
	hexKey := crypto.FromECDSA(privateKey1)
	hexString := "0x" + crypto.EncodeToString(hexKey)

	// Load back
	privateKey2, err := LoadPrivateKey(hexString)
	if err != nil {
		t.Fatalf("Failed to load private key: %v", err)
	}

	// Verify addresses match
	address1 := GetAddress(privateKey1)
	address2 := GetAddress(privateKey2)
	if address1 != address2 {
		t.Errorf("Addresses don't match: %s vs %s", address1, address2)
	}
}