package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
)

func TestInboundMetadataSurvivesPanelReadsAndLegacyEdits(t *testing.T) {
	s := enableTestService(t)
	saveInbound(t, s, "new", `{"type":"mixed","tag":"residential-in","listen":"127.0.0.1","listen_port":1080,"metadata":{"nodeType":"residential","resourceId":"res-001"}}`)

	var inbound model.Inbound
	if err := database.GetDB().Where("tag = ?", "residential-in").First(&inbound).Error; err != nil {
		t.Fatal(err)
	}

	list, err := s.Get("")
	if err != nil {
		t.Fatalf("list inbounds: %v", err)
	}
	encoded, err := json.Marshal(*list)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"resourceId":"res-001"`) {
		t.Fatalf("inbound list omitted metadata: %s", encoded)
	}

	// An edit from an older panel client has no metadata property; it must not erase it.
	saveInbound(t, s, "edit", `{"id":`+itoa(inbound.Id)+`,"type":"mixed","tag":"residential-in","listen":"127.0.0.1","listen_port":1080}`)
	if err := database.GetDB().First(&inbound, inbound.Id).Error; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(inbound.Metadata), "res-001") {
		t.Fatalf("legacy edit erased metadata: %s", inbound.Metadata)
	}

	configs, err := s.GetAllConfig(database.GetDB())
	if err != nil {
		t.Fatalf("build sing-box config: %v", err)
	}
	for _, config := range configs {
		if strings.Contains(string(config), "metadata") || strings.Contains(string(config), "res-001") {
			t.Fatalf("metadata leaked into sing-box config: %s", config)
		}
	}
}
