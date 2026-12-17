package v1alpha1

import (
	"encoding/json"
	"testing"
)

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
	// Existing entries from v1.0.7-alpha have only the outgoing mean and peer count.
	if roundTrip.Status.NodeIncomingLatency != nil || roundTrip.Status.NodeBidirectionalLatency != nil {
		t.Fatal("unexpected new latency fields in legacy status")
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
	for _, field := range []string{"nodeAverageLatency", "nodeIncomingLatency", "nodeBidirectionalLatency"} {
		if _, ok := fields[field]; ok {
			t.Fatalf("empty %s must be omitted", field)
		}
	}
}

func TestDirectionalLatencyStatus(t *testing.T) {
	const wire = `{"status":{
		"nodeAverageLatency":{"a":{"averageMicroseconds":0,"medianMicroseconds":0,"measuredPeers":1}},
		"nodeIncomingLatency":{"a":{"averageMicroseconds":8000,"medianMicroseconds":8000,"measuredPeers":1}},
		"nodeBidirectionalLatency":{"a":{"averageMicroseconds":4000,"medianMicroseconds":4000,"measuredPeers":1}}
	}}`
	var nt NetworkTopology
	if err := json.Unmarshal([]byte(wire), &nt); err != nil {
		t.Fatal(err)
	}

	// Mutate both the pointers and the maps in the copy. Zero must remain distinct from nil.
	copied := nt.DeepCopy()
	for _, table := range []map[string]NodeLatency{
		copied.Status.NodeAverageLatency, copied.Status.NodeIncomingLatency, copied.Status.NodeBidirectionalLatency,
	} {
		if table["a"].MedianMicroseconds == nil {
			t.Fatal("missing median in copied status")
		}
		*table["a"].MedianMicroseconds = 99
		delete(table, "a")
	}
	data, err := json.Marshal(nt)
	if err != nil {
		t.Fatal(err)
	}
	var roundTrip NetworkTopology
	if err := json.Unmarshal(data, &roundTrip); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		direction string
		entry     NodeLatency
		want      int64
	}{
		{"outgoing", roundTrip.Status.NodeAverageLatency["a"], 0},
		{"incoming", roundTrip.Status.NodeIncomingLatency["a"], 8000},
		{"bidirectional", roundTrip.Status.NodeBidirectionalLatency["a"], 4000},
	} {
		got := tc.entry
		if got.MeasuredPeers != 1 || got.AverageMicroseconds != tc.want || got.MedianMicroseconds == nil || *got.MedianMicroseconds != tc.want {
			t.Errorf("%s status changed after deep copy or JSON round trip: %+v", tc.direction, got)
		}
	}
}
