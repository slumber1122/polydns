package identity

import (
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
)

func personalSignHash(message string) []byte {
	prefix := fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(message))
	return crypto.Keccak256([]byte(prefix + message))
}

func SignMessage(message string, privateKey *ecdsa.PrivateKey) (string, error) {
	hash := personalSignHash(message)

	signature, err := crypto.Sign(hash, privateKey)
	if err != nil {
		return "", err
	}

	// Convert V from 0/1 to 27/28 according to Ethereum convention
	signature[64] += 27

	return "0x" + hex.EncodeToString(signature), nil
}

func RecoverSigner(message string, signature string) (string, error) {
	// Strip "0x" prefix
	if len(signature) < 2 || signature[:2] != "0x" {
		return "", fmt.Errorf("signature must have 0x prefix")
	}

	sigBytes, err := hex.DecodeString(signature[2:])
	if err != nil {
		return "", err
	}

	// Convert V from 27/28 to 0/1
	if sigBytes[64] >= 27 {
		sigBytes[64] -= 27
	}

	hash := personalSignHash(message)

	pubKey, err := crypto.SigToPub(hash, sigBytes)
	if err != nil {
		return "", err
	}

	address := crypto.PubkeyToAddress(*pubKey)
	return address.Hex(), nil
}

func BuildRegisterMessage(nodeName string, timestamp int64) string {
	return fmt.Sprintf("polydns-register-%s-%d", nodeName, timestamp)
}

func LoadPrivateKey(hexKey string) (*ecdsa.PrivateKey, error) {
	// Strip "0x" prefix if present
	if len(hexKey) >= 2 && hexKey[:2] == "0x" {
		hexKey = hexKey[2:]
	}

	return crypto.HexToECDSA(hexKey)
}

func GetAddress(privateKey *ecdsa.PrivateKey) string {
	address := crypto.PubkeyToAddress(privateKey.PublicKey)
	return address.Hex()
}