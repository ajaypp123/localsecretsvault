package utils

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListSecrets returns a list of secret names from the specified namespace.
func ListSecrets(namespace string) ([]string, error) {
	cs, err := GetClientset()
	if err != nil {
		return nil, err
	}
	secList, err := cs.CoreV1().Secrets(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("error listing secrets: %w", err)
	}
	var secrets []string
	for _, s := range secList.Items {
		secrets = append(secrets, s.Name)
	}
	return secrets, nil
}

// ReadSecret returns the secret data for the given secret name in the specified namespace.
func ReadSecret(namespace, secretName string) (map[string][]byte, error) {
	cs, err := GetClientset()
	if err != nil {
		return nil, err
	}
	secret, err := cs.CoreV1().Secrets(namespace).Get(context.TODO(), secretName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("error reading secret: %w", err)
	}
	return secret.Data, nil
}
