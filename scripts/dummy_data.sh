#!/bin/bash

# Function to set up dummy namespaces and secrets
setup() {
    echo "Setting up dummy namespaces and secrets..."

    # Array of dummy namespaces
    namespaces=("test-ns1" "test-ns2" "test-ns3" "test-ns4" "test-ns5")

    for ns in "${namespaces[@]}"; do
        # Create namespace
        kubectl create namespace "$ns" 2>/dev/null || echo "Namespace $ns already exists"

        # Create secrets in the namespace
        kubectl create secret generic secret1-$ns --from-literal=key1=value1 --from-literal=key2=value2 -n "$ns" 2>/dev/null || echo "Secret secret1-$ns already exists"
        kubectl create secret generic secret2-$ns --from-literal=user=admin --from-literal=pass=123456 -n "$ns" 2>/dev/null || echo "Secret secret2-$ns already exists"
        kubectl create secret generic secret3-$ns --from-literal=token=abc123 --from-literal=id=xyz789 -n "$ns" 2>/dev/null || echo "Secret secret3-$ns already exists"
    done

    echo "Setup complete. Created ${#namespaces[@]} namespaces with 3 secrets each."
}

# Function to destroy dummy namespaces
destroy() {
    echo "Destroying dummy namespaces..."

    # Array of dummy namespaces
    namespaces=("test-ns1" "test-ns2" "test-ns3" "test-ns4" "test-ns5")

    for ns in "${namespaces[@]}"; do
        # Delete namespace
        kubectl delete namespace "$ns" 2>/dev/null || echo "Namespace $ns not found"
    done

    echo "Destroy complete. All dummy namespaces removed."
}

# Main script logic
case "$1" in
    setup)
        setup
        ;;
    destroy)
        destroy
        ;;
    *)
        echo "Usage: $0 {setup|destroy}"
        exit 1
        ;;
esac
