package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"localsecretsvault/crypto"
	"localsecretsvault/store"
	"localsecretsvault/utils"

	"github.com/gin-gonic/gin"
)

// SecretRequest represents the payload to create a secret.
type SecretRequest struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// SetupRoutes registers the endpoints.
func SetupRoutes(router *gin.Engine) {
	// work with valt secret

	// Api to fetch all secret from namespace from store and should return name and id of secrets
	router.GET("/v1/namespaces/:namespace/secrets", listNamespaceSecrets)

	// Api to fetch secret name from id from store and return secret data
	router.GET("/v1/namespaces/:namespace/secrets/:id", getSecret)

	// Api to fetch all secret, id from all namespace and return structire data
	router.GET("/v1/secrets", listAllSecrets)

	// sync all secret
	router.POST("/v1/sync/namespaces/:namespace/secrets", syncNamespaceSecret)
	router.POST("/v1/sync/secrets", syncAllSecrets)
}

func listNamespaceSecrets(c *gin.Context) {
	namespace := strings.TrimSpace(c.Param("namespace"))
	ids := store.ListSecrets(namespace)
	secrets := make([]map[string]string, 0, len(ids))
	for _, id := range ids {
		secret, found := store.GetSecret(namespace, id)
		if found {
			secrets = append(secrets, map[string]string{
				"id":   id,
				"name": secret.Name,
			})
		}
	}
	c.JSON(http.StatusOK, gin.H{"secrets": secrets})
}

func getSecret(c *gin.Context) {
	namespace := strings.TrimSpace(c.Param("namespace"))
	id := c.Param("id")
	secret, found := store.GetSecret(namespace, id)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "secret not found"})
		return
	}
	decrypted, err := crypto.Decrypt(secret.EncryptedValue)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "decryption failed, error: " + err.Error()})
		return
	}
	decryptedData := make(map[string]string)
	for _, pair := range strings.Split(decrypted, ";") {
		if pair == "" {
			continue
		}
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) == 2 {
			decryptedData[kv[0]] = kv[1]
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"namespace": namespace,
		"id":        id,
		"data":      decryptedData,
	})
}

func listAllSecrets(c *gin.Context) {
	all := store.ListAllSecrets()
	structuredSecrets := make([]map[string]interface{}, 0)
	for namespace, ids := range all {
		for _, id := range ids {
			secret, found := store.GetSecret(namespace, id)
			if found {
				structuredSecrets = append(structuredSecrets, map[string]interface{}{
					"namespace": namespace,
					"id":        id,
					"name":      secret.Name,
				})
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"secrets": structuredSecrets})
}

// SyncNamespaceSecret fetches all secrets from the given namespace and stores them.
func syncNamespaceSecret(c *gin.Context) {
	namespace := c.Param("namespace")
	if namespace == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace parameter is required"})
		return
	}

	secretNames, err := utils.ListSecrets(namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to list secrets: %v", err)})
		return
	}

	for _, secretName := range secretNames {
		data, err := utils.ReadSecret(namespace, secretName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to read secret %s: %v", secretName, err)})
			return
		}
		formattedData := ""
		for key, value := range data {
			formattedData += fmt.Sprintf("%s=%s;", key, string(value))
		}
		encryptedValue, err := crypto.Encrypt(formattedData)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to encrypt secret %s: %v", secretName, err)})
			return
		}
		store.SaveSecret(namespace, secretName, store.Secret{
			Name:           secretName,
			EncryptedValue: encryptedValue,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("synced %d secrets from namespace %s", len(secretNames), namespace),
	})
}

// SyncAllSecrets fetches secrets from all namespaces and stores them.
func syncAllSecrets(c *gin.Context) {
	namespaces, err := utils.ListNamespaces()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to list namespaces: %v", err)})
		return
	}

	totalSecrets := 0
	for _, ns := range namespaces {
		secretNames, err := utils.ListSecrets(ns)
		if err != nil {
			// optionally log error and continue with next namespace
			continue
		}
		for _, secretName := range secretNames {
			data, err := utils.ReadSecret(ns, secretName)
			if err != nil {
				continue
			}
			formattedData := ""
			for key, value := range data {
				formattedData += fmt.Sprintf("%s=%s;", key, string(value))
			}
			encryptedValue, err := crypto.Encrypt(formattedData)
			if err != nil {
				continue
			}
			store.SaveSecret(ns, secretName, store.Secret{
				Name:           secretName,
				EncryptedValue: encryptedValue,
			})
			totalSecrets++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("synced total %d secrets from %d namespaces", totalSecrets, len(namespaces)),
	})
}
