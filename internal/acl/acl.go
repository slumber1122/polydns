package acl

import (
	"sync"
	"strings"
)

type ACL struct {
	mu      sync.RWMutex
	allowed map[string]bool
}

func New(allowed []string) *ACL {
	acl := &ACL{
		allowed: make(map[string]bool),
	}

	for _, wallet := range allowed {
		acl.allowed[strings.ToLower(wallet)] = true
	}

	return acl
}

func (a *ACL) IsAllowed(walletAddress string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.allowed[strings.ToLower(walletAddress)]
}

func (a *ACL) Add(walletAddress string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.allowed[strings.ToLower(walletAddress)] = true
}

func BidirectionalCheck(localACL *ACL, remoteWallet string, remoteACL *ACL, localWallet string) bool {
	localAllowed := localACL.IsAllowed(remoteWallet)
	remoteAllowed := remoteACL.IsAllowed(localWallet)

	return localAllowed && remoteAllowed
}