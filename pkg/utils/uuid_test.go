package utils

import (
	"strings"
	"testing"
)

func TestGenerateUUID(t *testing.T) {
	uuid := GenerateUUID()

	if uuid == "" {
		t.Error("UUID should not be empty")
	}

	if len(uuid) != 36 {
		t.Errorf("UUID should be 36 characters long, got %d", len(uuid))
	}

	parts := strings.Split(uuid, "-")
	if len(parts) != 5 {
		t.Errorf("UUID should have 5 parts separated by hyphens, got %d", len(parts))
	}

	if len(parts[0]) != 8 || len(parts[1]) != 4 || len(parts[2]) != 4 || len(parts[3]) != 4 || len(parts[4]) != 12 {
		t.Error("UUID parts should have correct lengths: 8-4-4-4-12")
	}
}

func TestGenerateUUIDUniqueness(t *testing.T) {
	uuids := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		uuid := GenerateUUID()
		if uuids[uuid] {
			t.Error("UUIDs should be unique")
		}
		uuids[uuid] = true
	}
}
