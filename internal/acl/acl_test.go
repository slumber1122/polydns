package acl

import (
	"testing"
)

func TestIsAllowed(t *testing.T) {
	acl := New([]string{"0xABC123", "0xDEF456"})

	if !acl.IsAllowed("0xABC123") {
		t.Errorf("Expected 0xABC123 to be allowed")
	}

	if !acl.IsAllowed("0xDEF456") {
		t.Errorf("Expected 0xDEF456 to be allowed")
	}

	if acl.IsAllowed("0xGHI789") {
		t.Errorf("Expected 0xGHI789 to be not allowed")
	}
}

func TestIsAllowedCaseInsensitive(t *testing.T) {
	acl := New([]string{"0xABC123"})

	if !acl.IsAllowed("0xabc123") {
		t.Errorf("Expected 0xabc123 to match 0xABC123 case insensitively")
	}

	if !acl.IsAllowed("0xABC123") {
		t.Errorf("Expected 0xABC123 to match itself")
	}

	if acl.IsAllowed("0xABC123XYZ") {
		t.Errorf("Expected 0xABC123XYZ to not match")
	}
}

func TestIsAllowedEmptyList(t *testing.T) {
	acl := New([]string{})

	if acl.IsAllowed("0xABC123") {
		t.Errorf("Expected empty ACL to reject all addresses")
	}

	if acl.IsAllowed("0xanything") {
		t.Errorf("Expected empty ACL to reject all addresses")
	}
}

func TestAddWallet(t *testing.T) {
	acl := New([]string{})

	if acl.IsAllowed("0xABC123") {
		t.Errorf("Expected empty ACL to reject new address")
	}

	acl.Add("0xABC123")

	if !acl.IsAllowed("0xABC123") {
		t.Errorf("Expected added address to be allowed")
	}

	if acl.IsAllowed("0xDEF456") {
		t.Errorf("Expected unadded address to be rejected")
	}
}

func TestBidirectionalCheck(t *testing.T) {
	localACL := New([]string{"0xRemote1", "0xRemote2"})
	remoteACL := New([]string{"0xLocal1", "0xLocal2"})

	if !BidirectionalCheck(localACL, "0xRemote1", remoteACL, "0xLocal1") {
		t.Errorf("Expected bidirectional check to pass when both ACLs allow each other")
	}

	if !BidirectionalCheck(localACL, "0xRemote2", remoteACL, "0xLocal2") {
		t.Errorf("Expected bidirectional check to pass when both ACLs allow each other")
	}
}

func TestBidirectionalCheckRejects(t *testing.T) {
	localACL := New([]string{"0xLocal1"})
	remoteACL := New([]string{})

	if BidirectionalCheck(localACL, "0xRemote1", remoteACL, "0xLocal1") {
		t.Errorf("Expected bidirectional check to fail when remote ACL rejects all")
	}

	if BidirectionalCheck(localACL, "0xLocal1", remoteACL, "0xRemote1") {
		t.Errorf("Expected bidirectional check to fail when remote ACL rejects all")
	}
}