package handlers

import (
	"fmt"
	"crypto/rand"
	"encoding/hex"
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
	router.POST("/v1/namespaces/:namespace/secrets", createSecret)
	router.GET("/v1/namespaces/:namespace/secrets/:id", getSecret)
	router.POST("/v1/namespaces/:namespace/secrets/:id/rotate", rotateSecret)
	router.GET("/v1/namespaces/:namespace/secrets", listNamespaceSecrets)
	router.GET("/v1/secrets", listAllSecrets)

	// sync all secret
	router.POST("/v1/sync/namespaces/:namespace/secrets", syncNamespaceSecret)
	router.POST("/v1/sync/secrets", syncAllSecrets)
}

func createSecret(c *gin.Context) {
	namespace := strings.TrimSpace(c.Param("namespace"))
	if namespace == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace required"})
		return
	}

	var req SecretRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload"})
		return
	}

	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Value) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and value are required"})
		return
	}
	if len(req.Value) > 1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "value exceeds maximum length"})
		return
	}

	encryptedValue, err := crypto.Encrypt(req.Value)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "encryption failed"})
		return
	}

	// Generate unique secret ID
	secretID, err := store.GenerateUUID()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate secret ID"})
		return
	}

	secret := store.Secret{
		Name:           req.Name,
		EncryptedValue: encryptedValue,
	}
	store.SaveSecret(namespace, secretID, secret)
	c.JSON(http.StatusCreated, gin.H{"id": secretID})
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "decryption failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"name": secret.Name, "value": decrypted})
}

func rotateSecret(c *gin.Context) {
	namespace := strings.TrimSpace(c.Param("namespace"))
	id := c.Param("id")
	secret, found := store.GetSecret(namespace, id)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "secret not found"})
		return
	}
	// Generate new random value (e.g., 16 bytes hex encoded)
	newValBytes := make([]byte, 16)
	_, err := rand.Read(newValBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate new value"})
		return
	}
	newValue := hex.EncodeToString(newValBytes)
	encrypted, err := crypto.Encrypt(newValue)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "encryption failed"})
		return
	}
	secret.EncryptedValue = encrypted
	store.SaveSecret(namespace, id, secret)
	c.JSON(http.StatusOK, gin.H{"new_value": newValue})
}

func listNamespaceSecrets(c *gin.Context) {
	namespace := strings.TrimSpace(c.Param("namespace"))
	ids := store.ListSecrets(namespace)
	c.JSON(http.StatusOK, gin.H{"secrets": ids})
}

func listAllSecrets(c *gin.Context) {
	all := store.ListAllSecrets()
	c.JSON(http.StatusOK, gin.H{"secrets": all})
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
		secretVal := fmt.Sprintf("%v", data) // string representation of secret data
		store.SaveSecret(namespace, secretName, store.Secret{
			Name:           secretName,
			EncryptedValue: secretVal,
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
			secretVal := fmt.Sprintf("%v", data)
			store.SaveSecret(ns, secretName, store.Secret{
				Name:           secretName,
				EncryptedValue: secretVal,
			})
			totalSecrets++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("synced total %d secrets from %d namespaces", totalSecrets, len(namespaces)),
	})
}