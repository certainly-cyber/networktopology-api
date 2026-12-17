package v1alpha1

import (
	"encoding/json"
	"testing"
)

// ===== BEGIN M2 =====

func TestNodeLatencyStatus(t *testing.T) {
	const wire = `{"status":{"nodeAverageLatency":{"worker.example":{"averageMicroseconds":0,"measuredPeers":2}}}}`
	var nt NetworkTopology
	if err := json.Unmarshal([]byte(wire), &nt); err != nil {
		t.Fatal(err)
	}
	copyNT := nt.DeepCopy()
	delete(copyNT.Status.NodeAverageLatency, "worker.example")
	data, err := json.Marshal(nt)
	if err != nil {
		t.Fatal(err)
	}
	var roundTrip NetworkTopology
	if err := json.Unmarshal(data, &roundTrip); err != nil {
		t.Fatal(err)
	}
	if got := roundTrip.Status.NodeAverageLatency["worker.example"]; got != (NodeLatency{AverageMicroseconds: 0, MeasuredPeers: 2}) {
		t.Fatalf("lost measurement after deepcopy or JSON round trip: %+v", got)
	}
	legacy, err := json.Marshal(copyNT.Status)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(legacy, &fields); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields["nodeAverageLatency"]; ok {
		t.Fatal("empty latency table must be omitted")
	}
}

// ===== END M2 =====
