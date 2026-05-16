package discovery

import "time"

type NodeRecord struct {
    WGPublicKey  string `json:"wg_pubkey"`
    Wallet       string `json:"wallet"`
    Name         string `json:"name"`
    Signature    string `json:"signature"`
    RegisteredAt int64  `json:"registered_at"`
}

type OnlineStatus struct {
    Wallet     string    `json:"wallet"`
    Name       string    `json:"name"`
    Endpoint   string    `json:"endpoint"`
    VirtualIP  string    `json:"virtual_ip"`
    NATType    string    `json:"nat_type"`
    LastSeen   time.Time `json:"last_seen"`
    RelayAvail bool      `json:"relay_available"`
}

func NodeDHTKey(wallet, name string) string {
    return "/polydns/node/" + wallet + "/" + name
}

func OnlineDHTKey(wallet, name string) string {
    return "/polydns/online/" + wallet + "/" + name
}

func PubSubTopic() string {
    return "polydns/status/v1"
}