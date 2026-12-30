# Deployment

Kubernetes manifests, managed with Kustomize.

- `k8s/base` – the API Deployment (with a migration init container) and Service.
- `k8s/overlays/staging` – the `sparmetric-staging` namespace.

The API reads its configuration from a Secret named `sparmetric-api` in the same
namespace. It is not in this repository. It must contain at least `DATABASE_URL`.

Render the manifests:

```bash
kubectl kustomize deploy/k8s/overlays/staging
```

Apply them:

```bash
kubectl apply -k deploy/k8s/overlays/staging
```

PostgreSQL and object storage are not deployed from here; staging and production
use managed services (the database of your choice and Amazon S3).
