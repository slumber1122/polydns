package discovery

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestPutAndGetNodeRecord(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	d, err := NewDiscovery(ctx, 0) // random port
	if err != nil {
		t.Fatalf("NewDiscovery: %v", err)
	}
	defer d.Close()

	record := &NodeRecord{
		WGPublicKey:  "test-pubkey-abc",
		Wallet:       "0xABC1230000000000000000000000000000000000",
		Name:         "testnode",
		Signature:    "0xsig",
		RegisteredAt: time.Now().Unix(),
	}

	err = d.PutNodeRecord(ctx, record)
	if err != nil {
		t.Fatalf("PutNodeRecord: %v", err)
	}

	got, err := d.GetNodeRecord(ctx, record.Wallet, record.Name)
	if err != nil {
		t.Fatalf("GetNodeRecord: %v", err)
	}

	if got.WGPublicKey != record.WGPublicKey {
		t.Errorf("wg_pubkey = %q, want %q", got.WGPublicKey, record.WGPublicKey)
	}
	if got.Wallet != record.Wallet {
		t.Errorf("wallet = %q, want %q", got.Wallet, record.Wallet)
	}
}

func TestPubSubBroadcast(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	d, err := NewDiscovery(ctx, 0)
	if err != nil {
		t.Fatalf("NewDiscovery: %v", err)
	}
	defer d.Close()

	status := &OnlineStatus{
		Wallet:     "0xABC1230000000000000000000000000000000000",
		Name:       "testnode",
		Endpoint:   "1.2.3.4:51820",
		VirtualIP:  "100.64.0.1",
		NATType:    "cone",
		LastSeen:   time.Now(),
		RelayAvail: true,
	}

	err = d.BroadcastOnlineStatus(ctx, status)
	if err != nil {
		t.Fatalf("BroadcastOnlineStatus: %v", err)
	}
}

func TestMarshalNodeRecord(t *testing.T) {
	record := &NodeRecord{
		WGPublicKey:  "pubkey",
		Wallet:       "0xABC",
		Name:         "node1",
		Signature:    "0xsig",
		RegisteredAt: 1000,
	}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	var got NodeRecord
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.WGPublicKey != record.WGPublicKey {
		t.Errorf("roundtrip failed: %q != %q", got.WGPublicKey, record.WGPublicKey)
	}
}
