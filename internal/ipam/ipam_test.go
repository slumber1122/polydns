package ipam

import (
	"net"
	"testing"
)

func TestAllocateDeterministic(t *testing.T) {
	wallet := "0x1234567890123456789012345678901234567890"
	name := "node1"

	ip1 := Allocate(wallet, name)
	ip2 := Allocate(wallet, name)

	if ip1 != ip2 {
		t.Errorf("Expected same IP for same wallet+name, got %s and %s", ip1, ip2)
	}
}

func TestAllocateDifferentNodes(t *testing.T) {
	wallet := "0x1234567890123456789012345678901234567890"

	ip1 := Allocate(wallet, "node1")
	ip2 := Allocate(wallet, "node2")

	if ip1 == ip2 {
		t.Errorf("Expected different IPs for different node names, got %s and %s", ip1, ip2)
	}
}

func TestAllocateDifferentWallets(t *testing.T) {
	name := "node1"

	ip1 := Allocate("0x1234567890123456789012345678901234567890", name)
	ip2 := Allocate("0x9876543210987654321098765432109876543210", name)

	if ip1 == ip2 {
		t.Errorf("Expected different IPs for different wallets, got %s and %s", ip1, ip2)
	}
}

func TestAllocateInRange(t *testing.T) {
	tests := []struct {
		wallet string
		name   string
	}{
		{"0x1234567890123456789012345678901234567890", "node1"},
		{"0x9876543210987654321098765432109876543210", "node2"},
		{"0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF", "test"},
	}

	for _, test := range tests {
		ip := Allocate(test.wallet, test.name)
		parsedIP := net.ParseIP(ip)
		if parsedIP == nil {
			t.Errorf("Expected valid IP, got %s", ip)
			continue
		}

		firstOctet := parsedIP[12] // First octet
		secondOctet := parsedIP[13] // Second octet

		if firstOctet != 100 {
			t.Errorf("Expected first octet 100, got %d", firstOctet)
		}

		if secondOctet < 64 || secondOctet > 127 {
			t.Errorf("Expected second octet between 64 and 127, got %d", secondOctet)
		}
	}
}