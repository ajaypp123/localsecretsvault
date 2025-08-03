package store

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

type Secret struct {
	Name           string
	EncryptedValue string
}

var (
	data  = make(map[string]map[string]Secret)
	mutex sync.RWMutex
)

// GenerateUUID generates a random unique identifier.
func GenerateUUID() (string, error) {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	// Return hex encoding of random bytes.
	return hex.EncodeToString(bytes), nil
}

// SaveSecret saves or updates a secret in the given namespace.
func SaveSecret(namespace, id string, secret Secret) {
	mutex.Lock()
	defer mutex.Unlock()
	if _, ok := data[namespace]; !ok {
		data[namespace] = make(map[string]Secret)
	}
	data[namespace][id] = secret
}

// GetSecret retrieves a secret by namespace and id.
func GetSecret(namespace, id string) (Secret, bool) {
	mutex.RLock()
	defer mutex.RUnlock()
	ns, ok := data[namespace]
	if !ok {
		return Secret{}, false
	}
	secret, found := ns[id]
	return secret, found
}

// ListSecrets returns all secret IDs for a given namespace.
func ListSecrets(namespace string) []string {
	mutex.RLock()
	defer mutex.RUnlock()
	ns, ok := data[namespace]
	if !ok {
		return []string{}
	}
	ids := make([]string, 0, len(ns))
	for id := range ns {
		ids = append(ids, id)
	}
	return ids
}

// ListAllSecrets returns a mapping of namespaces to their secret IDs.
func ListAllSecrets() map[string][]string {
	mutex.RLock()
	defer mutex.RUnlock()
	result := make(map[string][]string)
	for ns, secrets := range data {
		ids := make([]string, 0, len(secrets))
		for id := range secrets {
			ids = append(ids, id)
		}
		result[ns] = ids
	}
	return result
}
