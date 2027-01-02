# Deployment

The platform runs on the DigitalOcean Kubernetes cluster (`fra1`, kubectl
context `digitalocean`) in the `legio` namespace, installed as one Helm release
named `legio` from `deploy/helm/legio`.

## What the chart installs

| Resource | Purpose |
|---|---|
| `legio-site` Deployment and Service | The static landing page, served by nginx |
| `legio-api` Deployment and Service | The Go API (port 8080) and its metrics (port 9090, in-cluster only) |
| `legio-migrate` Job | Database migrations, run before every install and upgrade |
| `legio` Ingress | One host: `/api/` goes to the API, everything else to the site |
| `legio-api` ServiceMonitor | Has Prometheus (kube-prometheus-stack) scrape the API metrics |
| `legio-dashboard` ConfigMap | The "Legio / Site traffic" Grafana dashboard |

PostgreSQL is not deployed from here; it is a DigitalOcean managed database.

## What the cluster already provides

- **Ingress**: the NGINX Inc. controller (`nginx.org/ingress-controller`, class
  `nginx`), load balancer `157.245.20.223`. Its annotations use the `nginx.org/`
  prefix, not `nginx.ingress.kubernetes.io/`. It accepts one Ingress per host,
  which is why the chart sets `acme.cert-manager.io/http01-edit-in-place`.
- **Certificates**: cert-manager with the ClusterIssuer `letsencrypt-prod`
  (HTTP-01). The certificate is issued into the Secret `legio-tls` once the
  domain's DNS A record points at the load balancer.
- **Monitoring**: kube-prometheus-stack. Its Prometheus picks up ServiceMonitors
  from every namespace, and its Grafana loads any ConfigMap labelled
  `grafana_dashboard: "1"`.

## Before the first deploy

1. **Domain**: point an A record for the site's domain at `157.245.20.223`.
2. **Database**: create a database and a user for Legio in the managed
   PostgreSQL cluster, and allow the Kubernetes cluster in the database's
   trusted sources.
3. **Secret `legio-api`** in the `legio` namespace, holding `DATABASE_URL`
   (the connection string, with `sslmode=require`):

   ```bash
   kubectl -n legio create secret generic legio-api --from-literal=DATABASE_URL='postgres://...'
   ```

4. **Docker Hub**: the images are `docker.io/muraduiurie/legio-api` and
   `docker.io/muraduiurie/legio-site`. If the repositories are private, also
   create a pull secret and set `imagePullSecrets` (for example
   `--set 'imagePullSecrets[0].name=dockerhub'`).
5. **Deploy access for GitHub Actions**: a service account limited to the
   `legio` namespace.

   ```bash
   kubectl apply -f deploy/ci-access.yaml
   ```

   ```bash
   scripts/ci-kubeconfig.sh | gh secret set KUBE_CONFIG
   ```

## GitHub Actions configuration

The `publish` and `deploy` jobs in `.github/workflows/ci.yml` run on pushes to
`main`, after every check has passed, and only when `DEPLOY_ENABLED` is `true`.

| Name | Kind | Value |
|---|---|---|
| `DOCKERHUB_TOKEN` | secret | Docker Hub access token with read and write access |
| `KUBE_CONFIG` | secret | Output of `scripts/ci-kubeconfig.sh` |
| `DOCKERHUB_USERNAME` | variable | `muraduiurie` |
| `SITE_HOST` | variable | The public domain, e.g. `legio.md` |
| `DEPLOY_ENABLED` | variable | `true` to turn the deploy on |
| `SITE_PUBLISHED` | variable | Optional. `true` removes the draft banner and `noindex` from the site build |

## Deploying by hand

```bash
helm upgrade --install legio deploy/helm/legio --namespace legio --set host=legio.md --set image.tag=<commit-sha> --atomic --wait --timeout 5m
```

`--atomic` rolls the release back if the migration Job or the rollout fails.
Render without installing:

```bash
helm template legio deploy/helm/legio --namespace legio --set host=legio.md --set image.tag=test
```

## Traffic metrics

The API exposes Prometheus metrics on its own port, which the ingress never
routes to. They carry no visitor data: labels are route patterns and fixed
values only.

| Metric | Meaning |
|---|---|
| `sparmetric_landing_events_total{event,locale,release}` | Landing page visits (`landing_view`, one per browser session) |
| `sparmetric_opening_alert_requests_total{channel,locale,result}` | Form submissions by SMS or email, and whether they were registered or rejected |
| `sparmetric_http_requests_total{route,method,status}` | API requests |
| `sparmetric_http_request_duration_seconds{route}` | API response time |

Counters restart from zero when a pod restarts; the lasting totals are in the
database (`landing_event_counts`, `opening_alerts`).
