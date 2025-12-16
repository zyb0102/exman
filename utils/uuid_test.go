package utils

import (
	"exman/utils/system"
	"fmt"
	"testing"
)

func TestGenerateUUID(t *testing.T) {
	uuid := GenerateUUID()
	if uuid == "" {
		t.Error("Expected UUID to be generated, but got empty string")
	}

	if !IsValidUUID(uuid) {
		t.Errorf("Expected valid UUID, but got %s", uuid)
	}

	// 生成第二个UUID，确保它们不相同
	uuid2 := GenerateUUID()
	if uuid == uuid2 {
		t.Error("Expected two different UUIDs, but got the same")
	}
}

func TestIsValidUUID(t *testing.T) {
	validUUID := "550e8400-e29b-41d4-a716-446655440000"
	if !IsValidUUID(validUUID) {
		t.Errorf("Expected %s to be valid UUID", validUUID)
	}

	invalidUUID := "invalid-uuid"
	if IsValidUUID(invalidUUID) {
		t.Errorf("Expected %s to be invalid UUID", invalidUUID)
	}

	emptyUUID := ""
	if IsValidUUID(emptyUUID) {
		t.Errorf("Expected empty string to be invalid UUID")
	}
}

func TestSystemCmd(t *testing.T) {
	exePath := "D:\\ZYB\\diskless-workstation\\Wst-Server\\build\\wst-admin.exe"
	pid, err := system.GetProcessByPath(exePath)
	if err != nil {
		fmt.Println("Failed to get process by path:", err)
	}
	fmt.Println("Process ID:", pid)
}
