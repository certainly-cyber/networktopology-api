# Per-node latency statistics

`NetworkTopology` describes network costs between regions, zones, and segments in `spec.weights`. Even within the same zone, nodes can have different latencies to their peers. The per-node latency extension lets schedulers compare individual nodes using statistics that the controller precomputes from measurements.

The API retains the existing outgoing mean and adds the outgoing median, along with the mean and median for both incoming and bidirectional latency.

The [CRD](../../manifests/crd.yaml) and [Go types](../../pkg/apis/networktopology/v1alpha1/types.go) define three optional maps keyed by node name.

| Status map | Sample for node A and peer B |
| --- | --- |
| `nodeAverageLatency` | Outgoing latency from A to B |
| `nodeIncomingLatency` | Incoming latency from B to A |
| `nodeBidirectionalLatency` | Mean of A → B and B → A when both exist |

For each direction with valid samples, the controller reports `averageMicroseconds`, `medianMicroseconds`, and the number of contributing peers (`measuredPeers`). It counts peers independently for each direction. If a node has no valid samples in a direction, the controller omits it from that map.

The API allows `medianMicroseconds` to be omitted for backward compatibility. A missing field means the controller did not report a median. A value of `0` is a valid result.

Existing clients can still read the outgoing mean at `status.nodeAverageLatency[<node>].averageMicroseconds`. The updated CRD accepts older `nodeAverageLatency` entries that contain only `averageMicroseconds` and `measuredPeers`, so these entries need no migration.
