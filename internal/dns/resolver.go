package dns

import (
    "fmt"
    "strings"
    "sync"
)

type Resolver struct {
    mu      sync.RWMutex
    domain  string
    records map[string]string
}

func NewResolver(domain string) *Resolver {
    return &Resolver{
        domain:  domain,
        records: make(map[string]string),
    }
}

func (r *Resolver) AddRecord(name, ip string) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.records[name] = ip
}

func (r *Resolver) RemoveRecord(name string) {
    r.mu.Lock()
    defer r.mu.Unlock()
    delete(r.records, name)
}

func (r *Resolver) Resolve(hostname string) (string, error) {
    name := hostname
    suffix := "." + r.domain
    if strings.HasSuffix(hostname, suffix) {
        name = strings.TrimSuffix(hostname, suffix)
    } else if strings.Contains(hostname, ".") {
        return "", fmt.Errorf("not a .%s domain: %s", r.domain, hostname)
    }
    r.mu.RLock()
    defer r.mu.RUnlock()
    ip, ok := r.records[name]
    if !ok {
        return "", fmt.Errorf("unknown host: %s", hostname)
    }
    return ip, nil
}

func (r *Resolver) ListRecords() map[string]string {
    r.mu.RLock()
    defer r.mu.RUnlock()
    result := make(map[string]string, len(r.records))
    for k, v := range r.records {
        result[k] = v
    }
    return result
}