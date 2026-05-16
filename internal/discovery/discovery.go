package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/libp2p/go-libp2p"
	dht "github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/libp2p/go-libp2p/core/routing"
	record "github.com/libp2p/go-libp2p-record"
)

// polydnsValidator is a permissive validator that accepts any JSON record
// under the "polydns" DHT namespace.
type polydnsValidator struct{}

func (v *polydnsValidator) Validate(key string, value []byte) error {
	if len(value) == 0 {
		return fmt.Errorf("empty value for key %q", key)
	}
	return nil
}

func (v *polydnsValidator) Select(key string, values [][]byte) (int, error) {
	if len(values) == 0 {
		return 0, fmt.Errorf("no values to select from for key %q", key)
	}
	return 0, nil
}

var _ record.Validator = (*polydnsValidator)(nil)

type Discovery struct {
	host   host.Host
	kadDHT *dht.IpfsDHT
	pubsub *pubsub.PubSub
	topic  *pubsub.Topic
	sub    *pubsub.Subscription
}

func NewDiscovery(ctx context.Context, listenPort int) (*Discovery, error) {
	var kadDHT *dht.IpfsDHT

	opts := []libp2p.Option{
		libp2p.Routing(func(h host.Host) (routing.PeerRouting, error) {
			var err error
			kadDHT, err = dht.New(ctx, h,
					dht.Mode(dht.ModeServer),
					dht.ProtocolPrefix(protocol.ID("/polydns")),
					dht.NamespacedValidator("polydns", &polydnsValidator{}),
				)
			return kadDHT, err
		}),
	}

	if listenPort > 0 {
		opts = append(opts, libp2p.ListenAddrStrings(
			fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", listenPort),
		))
	} else {
		opts = append(opts, libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/0"))
	}

	h, err := libp2p.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("create libp2p host: %w", err)
	}

	if err := kadDHT.Bootstrap(ctx); err != nil {
		h.Close()
		return nil, fmt.Errorf("bootstrap DHT: %w", err)
	}

	ps, err := pubsub.NewGossipSub(ctx, h)
	if err != nil {
		h.Close()
		return nil, fmt.Errorf("create pubsub: %w", err)
	}

	topic, err := ps.Join(PubSubTopic())
	if err != nil {
		h.Close()
		return nil, fmt.Errorf("join pubsub topic: %w", err)
	}

	sub, err := topic.Subscribe()
	if err != nil {
		h.Close()
		return nil, fmt.Errorf("subscribe: %w", err)
	}

	return &Discovery{
		host:   h,
		kadDHT: kadDHT,
		pubsub: ps,
		topic:  topic,
		sub:    sub,
	}, nil
}

func (d *Discovery) ConnectToBootstrap(ctx context.Context, bootstrapAddrs []string) error {
	for _, addr := range bootstrapAddrs {
		peerInfo, err := parsePeerInfo(addr)
		if err != nil {
			log.Printf("warning: invalid bootstrap addr %q: %v", addr, err)
			continue
		}
		if err := d.host.Connect(ctx, *peerInfo); err != nil {
			log.Printf("warning: failed to connect to bootstrap %q: %v", addr, err)
			continue
		}
		log.Printf("connected to bootstrap: %s", peerInfo.ID)
	}
	return nil
}

func (d *Discovery) PutNodeRecord(ctx context.Context, record *NodeRecord) error {
	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("marshal record: %w", err)
	}
	key := NodeDHTKey(record.Wallet, record.Name)
	if err := d.kadDHT.PutValue(ctx, key, data); err != nil {
		// PutValue stores locally first, then replicates to peers.
		// If the routing table is empty (no peers), replication fails but
		// the local put succeeded. Allow this in single-node mode.
		if !strings.Contains(err.Error(), "failed to find any peer in table") {
			return fmt.Errorf("DHT put: %w", err)
		}
	}
	return nil
}

func (d *Discovery) GetNodeRecord(ctx context.Context, wallet, name string) (*NodeRecord, error) {
	key := NodeDHTKey(wallet, name)
	data, err := d.kadDHT.GetValue(ctx, key, routing.Offline)
	if err != nil {
		return nil, fmt.Errorf("DHT get: %w", err)
	}
	var record NodeRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, fmt.Errorf("unmarshal record: %w", err)
	}
	return &record, nil
}

func (d *Discovery) BroadcastOnlineStatus(ctx context.Context, status *OnlineStatus) error {
	data, err := json.Marshal(status)
	if err != nil {
		return fmt.Errorf("marshal status: %w", err)
	}
	return d.topic.Publish(ctx, data)
}

func (d *Discovery) ListenOnlineStatus(ctx context.Context) <-chan *OnlineStatus {
	ch := make(chan *OnlineStatus, 16)
	go func() {
		defer close(ch)
		for {
			msg, err := d.sub.Next(ctx)
			if err != nil {
				return
			}
			var status OnlineStatus
			if err := json.Unmarshal(msg.Data, &status); err != nil {
				log.Printf("warning: invalid online status message: %v", err)
				continue
			}
			select {
			case ch <- &status:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}

func (d *Discovery) PeerID() string {
	return d.host.ID().String()
}

func (d *Discovery) Addrs() []string {
	var addrs []string
	for _, a := range d.host.Addrs() {
		addrs = append(addrs, a.String()+"/p2p/"+d.host.ID().String())
	}
	return addrs
}

func (d *Discovery) Host() host.Host {
	return d.host
}

func (d *Discovery) Close() error {
	if d.sub != nil {
		d.sub.Cancel()
	}
	return d.host.Close()
}
