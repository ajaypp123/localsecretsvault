package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

var (
	clientset *kubernetes.Clientset
	once      sync.Once
)

// GetClientset returns a singleton *kubernetes.Clientset.
func GetClientset() (*kubernetes.Clientset, error) {
	var err error
	once.Do(func() {
		// Resolve kubeconfig path.
		kubeconfig := os.Getenv("KUBECONFIG")
		if kubeconfig == "" {
			home := os.Getenv("HOME")
			kubeconfig = filepath.Join(home, ".kube/config")
		}
		// Build config from kubeconfig file.
		config, e := clientcmd.BuildConfigFromFlags("", kubeconfig)
		if e != nil {
			err = fmt.Errorf("error building kubeconfig: %w", e)
			return
		}
		// Create clientset.
		clientset, e = kubernetes.NewForConfig(config)
		if e != nil {
			err = fmt.Errorf("error creating clientset: %w", e)
		}
	})
	return clientset, err
}
