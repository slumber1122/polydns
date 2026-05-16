package dns

import "testing"

func TestResolveLocal(t *testing.T) {
    r := NewResolver("poly")
    r.AddRecord("myserver", "100.64.12.34")
    r.AddRecord("laptop", "100.64.56.78")
    ip, err := r.Resolve("myserver.poly")
    if err != nil {
        t.Fatalf("Resolve: %v", err)
    }
    if ip != "100.64.12.34" {
        t.Errorf("ip = %q, want 100.64.12.34", ip)
    }
}

func TestResolveUnknownHost(t *testing.T) {
    r := NewResolver("poly")
    _, err := r.Resolve("unknown.poly")
    if err == nil {
        t.Error("expected error for unknown host")
    }
}

func TestResolveNonPolyDomain(t *testing.T) {
    r := NewResolver("poly")
    _, err := r.Resolve("example.com")
    if err == nil {
        t.Error("expected error for non-.poly domain")
    }
}

func TestResolveWithoutSuffix(t *testing.T) {
    r := NewResolver("poly")
    r.AddRecord("myserver", "100.64.12.34")
    ip, err := r.Resolve("myserver")
    if err != nil {
        t.Fatalf("Resolve without suffix: %v", err)
    }
    if ip != "100.64.12.34" {
        t.Errorf("ip = %q, want 100.64.12.34", ip)
    }
}

func TestRemoveRecord(t *testing.T) {
    r := NewResolver("poly")
    r.AddRecord("myserver", "100.64.12.34")
    r.RemoveRecord("myserver")
    _, err := r.Resolve("myserver.poly")
    if err == nil {
        t.Error("expected error after removing record")
    }
}