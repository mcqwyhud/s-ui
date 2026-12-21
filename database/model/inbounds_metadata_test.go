package model

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInboundMetadataIsSeparateFromSingBoxOptions(t *testing.T) {
	var inbound Inbound
	input := []byte(`{"id":7,"type":"mixed","tag":"residential-in","listen":"127.0.0.1","listen_port":1080,"metadata":{"nodeType":"residential","resourceId":"res-001","outboundTag":"residential-out-001"}}`)
	if err := inbound.UnmarshalJSON(input); err != nil {
		t.Fatalf("unmarshal inbound: %v", err)
	}
	if !inbound.MetadataSet {
		t.Fatal("metadata field was not detected")
	}
	if !json.Valid(inbound.Metadata) || !strings.Contains(string(inbound.Metadata), "res-001") {
		t.Fatalf("metadata was not retained: %s", inbound.Metadata)
	}
	if strings.Contains(string(inbound.Options), "metadata") {
		t.Fatalf("metadata leaked into protocol options: %s", inbound.Options)
	}

	config, err := inbound.MarshalJSON()
	if err != nil {
		t.Fatalf("marshal sing-box config: %v", err)
	}
	if strings.Contains(string(config), "metadata") || strings.Contains(string(config), "res-001") {
		t.Fatalf("business metadata leaked into sing-box config: %s", config)
	}

	full, err := inbound.MarshalFull()
	if err != nil {
		t.Fatalf("marshal full inbound: %v", err)
	}
	metadata, ok := (*full)["metadata"]
	if !ok {
		t.Fatalf("full inbound omitted metadata: %#v", *full)
	}
	encoded, err := json.Marshal(metadata)
	if err != nil || !strings.Contains(string(encoded), "res-001") {
		t.Fatalf("full inbound metadata is incorrect: %s, err=%v", encoded, err)
	}
}

func TestInboundMetadataOmittedCanBeDistinguishedFromExplicitEmpty(t *testing.T) {
	var omitted Inbound
	if err := omitted.UnmarshalJSON([]byte(`{"type":"mixed","tag":"legacy","listen":"127.0.0.1"}`)); err != nil {
		t.Fatal(err)
	}
	if omitted.MetadataSet {
		t.Fatal("omitted metadata must not be treated as an explicit update")
	}

	var explicit Inbound
	if err := explicit.UnmarshalJSON([]byte(`{"type":"mixed","tag":"legacy","metadata":{}}`)); err != nil {
		t.Fatal(err)
	}
	if !explicit.MetadataSet {
		t.Fatal("explicit empty metadata must be treated as an update")
	}
}
