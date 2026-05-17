package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/libp2p/go-libp2p"
	dht "github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/routing"
)

func main() {
	port := 9400
	if len(os.Args) > 1 {
		fmt.Sscanf(os.Args[1], "%d", &port)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var kadDHT *dht.IpfsDHT

	h, err := libp2p.New(
		libp2p.ListenAddrStrings(fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", port)),
		libp2p.EnableRelayService(),
		libp2p.EnableHolePunching(),
		libp2p.Routing(func(h host.Host) (routing.PeerRouting, error) {
			var err error
			kadDHT, err = dht.New(ctx, h, dht.Mode(dht.ModeServer))
			return kadDHT, err
		}),
	)
	if err != nil {
		log.Fatalf("create host: %v", err)
	}
	defer h.Close()

	if err := kadDHT.Bootstrap(ctx); err != nil {
		log.Fatalf("bootstrap DHT: %v", err)
	}

	// Start GossipSub so the bootstrap relays PubSub messages between nodes
	ps, err := pubsub.NewGossipSub(ctx, h)
	if err != nil {
		log.Fatalf("create pubsub: %v", err)
	}
	topic, err := ps.Join("polydns/status/v1")
	if err != nil {
		log.Fatalf("join pubsub topic: %v", err)
	}
	if _, err := topic.Subscribe(); err != nil {
		log.Fatalf("subscribe: %v", err)
	}

	fmt.Printf("PolyDNS Bootstrap Node\n")
	fmt.Printf("  Peer ID: %s\n", h.ID())
	fmt.Printf("  Listening on:\n")
	for _, addr := range h.Addrs() {
		fmt.Printf("    %s/p2p/%s\n", addr, h.ID())
	}
	fmt.Printf("  Port: %d\n", port)
	fmt.Println("\nWaiting for connections... (Ctrl+C to stop)")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	fmt.Println("\nShutting down...")
}