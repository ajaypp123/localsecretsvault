package utils

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListNamespaces reads the kubeconfig from $KUBECONFIG or ~/.kube/config and returns all namespace names.
func ListNamespaces() ([]string, error) {
	cs, err := GetClientset()
	if err != nil {
		return nil, fmt.Errorf("error getting clientset: %w", err)
	}

	// List namespaces.
	nsList, err := cs.CoreV1().Namespaces().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("error listing namespaces: %w", err)
	}

	var namespaces []string
	for _, ns := range nsList.Items {
		namespaces = append(namespaces, ns.Name)
	}
	return namespaces, nil
}
