package ipam

import (
	"crypto/sha3"
	"encoding/binary"
	"fmt"
	"net"
)

// Allocate returns a deterministic IP address for a given wallet and node name.
// The IP will be in the 100.64.0.0/10 range.
func Allocate(walletAddress string, nodeName string) string {
	// Create keccak256 hash of wallet + node
	hasher := sha3.NewLegacyKeccak256()
	hasher.Write([]byte(walletAddress + nodeName))
	hash := hasher.Sum(nil)[:3] // Take first 3 bytes

	// First octet: always 100
	// Second octet: 64 + (hash[0] & 0x3F) - maps 0-63 to 64-127
	// Third octet: hash[1]
	// Fourth octet: hash[2]
	ip := net.IPv4(
		100,
		64+(hash[0]&0x3F),
		hash[1],
		hash[2],
	)

	return ip.String()
}

// MustAllocate is like Allocate but panics on error (should never happen)
func MustAllocate(walletAddress, nodeName string) string {
	ip := Allocate(walletAddress, nodeName)
	if ip == "" {
		panic("IP allocation failed")
	}
	return ip
}

// GetSubnet returns the subnet used for allocation
func GetSubnet() string {
	return "100.64.0.0/10"
}