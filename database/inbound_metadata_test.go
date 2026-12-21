package database

import (
	"testing"

	"github.com/alireza0/s-ui/database/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestInboundMetadataColumnIsAddedToExistingSchema(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	// Represent the inbound table as it existed before metadata was introduced.
	type legacyInbound struct {
		Id      uint   `gorm:"primaryKey;autoIncrement"`
		Type    string
		Tag     string
		Enable  bool
		TlsId   uint
		Addrs   []byte
		OutJson []byte
		Options []byte
	}
	if err := db.Table("inbounds").AutoMigrate(&legacyInbound{}); err != nil {
		t.Fatalf("create legacy schema: %v", err)
	}
	if db.Migrator().HasColumn("inbounds", "metadata") {
		t.Fatal("legacy schema unexpectedly has metadata")
	}

	if err := db.AutoMigrate(&model.Inbound{}); err != nil {
		t.Fatalf("migrate inbound schema: %v", err)
	}
	if !db.Migrator().HasColumn("inbounds", "metadata") {
		t.Fatal("AutoMigrate did not add metadata column")
	}

	inbound := model.Inbound{Type: "mixed", Tag: "test", Metadata: []byte(`{"nodeType":"residential"}`)}
	if err := db.Create(&inbound).Error; err != nil {
		t.Fatalf("insert inbound with metadata: %v", err)
	}
	var loaded model.Inbound
	if err := db.First(&loaded, inbound.Id).Error; err != nil {
		t.Fatalf("read inbound: %v", err)
	}
	if string(loaded.Metadata) != string(inbound.Metadata) {
		t.Fatalf("metadata did not round-trip: got %s, want %s", loaded.Metadata, inbound.Metadata)
	}
}
