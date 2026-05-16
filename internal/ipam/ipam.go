package ipam

import (
	"crypto/sha3"
	"net"
)

// Allocate returns a deterministic IP address for a given wallet and node name.
// The IP will be in the 100.64.0.0/10 range.
func Allocate(walletAddress string, nodeName string) string {
	// Create keccak256 hash of wallet + node
	hasher := sha3.New256()
	hasher.Write([]byte(walletAddress + nodeName))
	hash := hasher.Sum(nil)[:3] // Take first 3 bytes

	// First octet: always 100
	// Second octet: 64 + (hash[0] % 64) - maps 0-63 to 64-127
	// Third octet: hash[1]
	// Fourth octet: hash[2]
	// Convert byte values to their unsigned integer representation
	secondOctet := uint64(hash[0]) % 64
	thirdOctet := uint64(hash[1])
	fourthOctet := uint64(hash[2])

	ip := net.IPv4(
		100,
		64+uint8(secondOctet),
		uint8(thirdOctet),
		uint8(fourthOctet),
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