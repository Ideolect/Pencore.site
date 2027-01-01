# Sample Bank (a synthetic fixture company)

Sample Bank is not a customer, a partner or a production system. It is a **synthetic** company built
from this repository's own twins so the console and the demo can show what Pencore really finds. The
page always says **Sample company**.

| Part | Source in this repository |
|---|---|
| Kubernetes cluster, app, exposed database | `examples/vulnerable/{cluster,app,db}.yaml` |
| AWS account twin | `examples/aws/vulnerable/acme-shop.snaws.json` |
| The same database shapes as the data discovery tests | `internal/data/discover/testdata/k8s/databases.yaml` |
| A data exposure | `data/customer-records.env` (synthetic class samples) and the public S3 buckets in the AWS twin |
| A scripted live change | `live-event/payments-db.yaml`, written only into a private copy |

Every file's SHA-256 is in `fixture.json`. The demo refuses to run if a file changes or an extra file
appears. The fixture is copied to a temporary folder and only that copy is read (and, for the live
event, changed). No real system is touched, and no sampled value leaves the data model.

Run it:

```
go run ./demo/cmd/pencore-demo --once --live
go run ./demo/cmd/pencore-demo --live                 # console on http://127.0.0.1:8788
go run ./demo/cmd/pencore-demo --once --metrics-out demo-out/metrics.prom --grafana-out demo-out/dashboard.json
```

The Grafana dashboard reads only series that `pencore-demo` really exports (`pencore_bugs`,
`pencore_demo_*`), so no number on it is hand-written.
