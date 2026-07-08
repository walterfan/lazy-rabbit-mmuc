# Deploy

Container and Kubernetes manifests for lazy-rabbit-mmuc. The image is a single
artifact: the Go server serves the built Vue frontend plus the `/ws`, `/metrics`,
and `/healthz` endpoints.

## Docker

Build (context is the repo root):

```bash
docker build -f deploy/Dockerfile -t lazy-rabbit-mmuc:latest .
```

Run:

```bash
docker run --rm -p 8750:8750 lazy-rabbit-mmuc:latest
# open http://localhost:8750/
```

## docker compose

```bash
# HTTP
docker compose -f deploy/docker-compose.yaml up --build
# open http://localhost:8750/
```

HTTPS/WSS — generate certs at the repo root first, then point the env at the
mounted paths:

```bash
./generate-certs.sh            # writes ./certs/server.{crt,key}
TLS_CERT=/certs/server.crt TLS_KEY=/certs/server.key \
  docker compose -f deploy/docker-compose.yaml up --build
# open https://localhost:8750/
```

## Kubernetes

```bash
# Load the image into your cluster first (e.g. kind load / minikube image load),
# or push it to a registry and update the image in deployment.yaml.
kubectl apply -f deploy/k8s/deployment.yaml
kubectl apply -f deploy/k8s/service.yaml

# Optional: HTTPS via ingress (needs an nginx ingress controller + TLS secret).
kubectl create secret tls lazy-rabbit-mmuc-tls \
  --cert=certs/server.crt --key=certs/server.key
kubectl apply -f deploy/k8s/ingress.yaml
```

### TLS options in Kubernetes

- **Terminate at the Ingress** (recommended): keep the pod on HTTP; the ingress
  handles TLS. WebSocket upgrade + long timeouts are configured in `ingress.yaml`.
- **In-pod TLS**: mount the `lazy-rabbit-mmuc-tls` secret and set `TLS_CERT` /
  `TLS_KEY` (see the commented block in `deployment.yaml`).

## Configuration

| Env               | Default                          | Purpose                                       |
| ----------------- | -------------------------------- | --------------------------------------------- |
| `ADDR`            | `:8750`                          | Listen address                                |
| `STATIC_DIR`      | `/app/frontend/dist`             | Built frontend directory                      |
| `TLS_CERT`        | *(empty)*                        | Cert path; set with `TLS_KEY` for HTTPS       |
| `TLS_KEY`         | *(empty)*                        | Key path; set with `TLS_CERT` for HTTPS       |
| `STUN_URLS`       | `stun:stun.l.google.com:19302`   | Comma-separated STUN URLs (audio)             |
| `TURN_URLS`       | *(empty)*                        | Comma-separated TURN URLs (audio, sym. NAT)   |
| `TURN_USERNAME`   | *(empty)*                        | TURN long-term credential username            |
| `TURN_CREDENTIAL` | *(empty)*                        | TURN long-term credential password            |
| `UDP_MUX_PORT`    | *(unset → ephemeral)*            | Single UDP port for SRTP media (SFU)          |

## Audio (WebRTC / Pion SFU)

Audio uses a server-side SFU built on Pion. Occupants publish one Opus mic track
and the server forwards it to the other occupants of the room. Notes:

- **Secure context required**: browsers only allow microphone capture over
  HTTPS/WSS (or `localhost`). Terminate TLS at the Ingress or run in-pod TLS.
- **UDP media**: SRTP flows over UDP. The server multiplexes all peer connections
  onto the single `UDP_MUX_PORT` (default `7881` in the manifests). This port
  must be reachable by peers:
  - `docker-compose.yaml` publishes `${UDP_MUX_PORT}/udp`.
  - k8s exposes a `media` UDP port on the Deployment and Service. A `ClusterIP`
    Service does not reach external clients over UDP — use a `NodePort` /
    `LoadBalancer` that forwards this UDP port, **or** configure TURN.
- **STUN/TURN**: STUN (`STUN_URLS`) resolves reflexive candidates for most NATs.
  For symmetric NAT (or when UDP can't be exposed), run a TURN server and set
  `TURN_URLS` + credentials.
- **Single-pod SFU**: peer-connection and forwarding state is in-memory in the
  one pod. Media UDP must route to that pod; keep `replicas: 1` (see below).

## Scaling note

Room, occupant, and SFU state is **in-memory per pod**. Chat and audio are only
consistent within a single pod, so keep `replicas: 1` until a shared
`RoomRegistry` (e.g. Redis) and a multi-pod SFU strategy are added. Horizontal
scaling is a documented non-goal for the current phase.
```
