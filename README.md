# Local Secrets Vault with Namespaces

## Requirements
- Go 1.22+
- Docker

## Build and Run

### Using Docker
1. Build the Docker image:
   ```
   docker build -t secret-valt .
   ```
2. Run the Docker container:
   ```
   docker run -p 8080:8080 -e SECRET_KEY="your32byteSECRET_KEY_here" secret-valt
   ```

### Testing with curl

- **Store a new secret in a namespace:**
  ```
  curl -X POST http://localhost:8080/namespaces/test/secrets \
       -H "Content-Type: application/json" \
       -d '{"name": "mySecret", "value": "superSecretValue"}'
  ```

- **Retrieve a secret:**
  ```
  curl http://localhost:8080/namespaces/test/secrets/<secretID>
  ```

- **Rotate a secret:**
  ```
  curl -X POST http://localhost:8080/namespaces/test/secrets/<secretID>/rotate
  ```

- **List all secret IDs in a namespace:**
  ```
  curl http://localhost:8080/namespaces/test/secrets
  ```

- **List all secrets across namespaces:**
  ```
  curl http://localhost:8080/secrets
  ```
