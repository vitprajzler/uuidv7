package uuidv7

import (
	"encoding/binary"
	"encoding/json"
	"testing"
	"time"
)

func TestGenerateRandomUuidV7(t *testing.T) {
	// Test that we can generate multiple UUIDs
	uuid1 := GenerateRandomUuidV7()
	uuid2 := GenerateRandomUuidV7()

	// Verify they are different
	if uuid1 == uuid2 {
		t.Errorf("Generated UUIDs should be different: %v == %v", uuid1, uuid2)
	}

	// Verify they are valid UUIDs
	if uuid1.String() == "" {
		t.Error("UUID1 string should not be empty")
	}
	if uuid2.String() == "" {
		t.Error("UUID2 string should not be empty")
	}

	// Verify they are UUID version 7
	if uuid1[6]&0xF0 != 0x70 {
		t.Errorf("UUID1 should be version 7, got: %x", uuid1[6]&0xF0)
	}
	if uuid2[6]&0xF0 != 0x70 {
		t.Errorf("UUID2 should be version 7, got: %x", uuid2[6]&0xF0)
	}

	// Verify they have the correct variant (RFC4122)
	if uuid1[8]&0xC0 != 0x80 {
		t.Errorf("UUID1 should have RFC4122 variant, got: %x", uuid1[8]&0xC0)
	}
	if uuid2[8]&0xC0 != 0x80 {
		t.Errorf("UUID2 should have RFC4122 variant, got: %x", uuid2[8]&0xC0)
	}

	// Verify the first 48 bits contain a reasonable timestamp
	// Extract timestamp from first 6 bytes
	ts1 := int64(binary.BigEndian.Uint64(uuid1[0:8]) >> 16)
	ts2 := int64(binary.BigEndian.Uint64(uuid2[0:8]) >> 16)

	now := time.Now().UnixMilli()

	// Timestamps should be within reasonable bounds (within last 10 seconds)
	if ts1 < now-10000 {
		t.Errorf("UUID1 timestamp too old: %d < %d", ts1, now-10000)
	}
	if ts1 > now+1000 {
		t.Errorf("UUID1 timestamp too far in future: %d > %d", ts1, now+1000)
	}
	if ts2 < now-10000 {
		t.Errorf("UUID2 timestamp too old: %d < %d", ts2, now-10000)
	}
	if ts2 > now+1000 {
		t.Errorf("UUID2 timestamp too far in future: %d > %d", ts2, now+1000)
	}
}

func TestUUIDv7_MarshalJSON(t *testing.T) {
	// Create a test UUID
	testUUID, err := ParseUUID("123e4567-e89b-12d3-a456-426614174000")
	if err != nil {
		t.Fatalf("Failed to parse test UUID: %v", err)
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(testUUID)
	if err != nil {
		t.Fatalf("Failed to marshal UUID to JSON: %v", err)
	}

	// Verify the JSON string
	expected := `"123e4567-e89b-12d3-a456-426614174000"`
	if string(jsonData) != expected {
		t.Errorf("Expected JSON: %s, got: %s", expected, string(jsonData))
	}
}

func TestUUIDv7_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		jsonStr string
		want    string
		wantErr bool
	}{
		{
			name:    "valid UUID string",
			jsonStr: `"123e4567-e89b-12d3-a456-426614174000"`,
			want:    "123e4567-e89b-12d3-a456-426614174000",
			wantErr: false,
		},
		{
			name:    "invalid UUID string",
			jsonStr: `"invalid-uuid"`,
			wantErr: true,
		},
		{
			name:    "empty string",
			jsonStr: `""`,
			wantErr: true,
		},
		{
			name:    "null",
			jsonStr: `null`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var testUUID UUIDv7
			err := testUUID.UnmarshalJSON([]byte(tt.jsonStr))

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				} else if testUUID.String() != tt.want {
					t.Errorf("Expected UUID: %s, got: %s", tt.want, testUUID.String())
				}
			}
		})
	}
}

func TestUUIDv7_JSONRoundTrip(t *testing.T) {
	// Test that marshaling and unmarshaling preserves the UUID
	original := GenerateRandomUuidV7()

	// Marshal to JSON
	jsonData, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Failed to marshal UUID to JSON: %v", err)
	}

	// Unmarshal back
	var unmarshaled UUIDv7
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal UUID from JSON: %v", err)
	}

	// Verify they are equal
	if original != unmarshaled {
		t.Errorf("UUID changed during JSON round trip: original=%v, unmarshaled=%v", original, unmarshaled)
	}
}

func TestUUIDv7_StringConversion(t *testing.T) {
	// Test conversion between UUIDv7 and string
	testUUID, err := ParseUUID("123e4567-e89b-12d3-a456-426614174000")
	if err != nil {
		t.Fatalf("Failed to parse test UUID: %v", err)
	}

	// Convert to string
	uuidStr := testUUID.String()
	expected := "123e4567-e89b-12d3-a456-426614174000"
	if uuidStr != expected {
		t.Errorf("Expected UUID string: %s, got: %s", expected, uuidStr)
	}

	// Convert back to UUIDv7
	parsedUUID, err := ParseUUID(uuidStr)
	if err != nil {
		t.Fatalf("Failed to parse UUID string back: %v", err)
	}

	if testUUID != parsedUUID {
		t.Errorf("UUID changed during string conversion: original=%v, parsed=%v", testUUID, parsedUUID)
	}
}

func TestUUIDv7_Uniqueness(t *testing.T) {
	// Generate many UUIDs and verify they are unique
	const numUUIDs = 1000
	uuids := make(map[UUIDv7]bool)

	for i := 0; i < numUUIDs; i++ {
		uuid := GenerateRandomUuidV7()
		if uuids[uuid] {
			t.Errorf("Duplicate UUID generated: %v", uuid)
		}
		uuids[uuid] = true
	}

	if len(uuids) != numUUIDs {
		t.Errorf("Expected %d unique UUIDs, got %d", numUUIDs, len(uuids))
	}
}

func TestUUIDv7_TimestampOrdering(t *testing.T) {
	// Test that UUIDs generated in sequence have increasing timestamps
	uuids := make([]UUIDv7, 10)

	// Generate UUIDs with small delays
	for i := 0; i < 10; i++ {
		uuids[i] = GenerateRandomUuidV7()
		time.Sleep(time.Millisecond)
	}

	// Extract timestamps
	timestamps := make([]int64, 10)
	for i, uuid := range uuids {
		timestamps[i] = int64(binary.BigEndian.Uint64(uuid[0:8]) >> 16)
	}

	// Verify timestamps are in ascending order
	for i := 1; i < len(timestamps); i++ {
		if timestamps[i] < timestamps[i-1] {
			t.Errorf("Timestamp %d should be >= timestamp %d, got %d < %d", i, i-1, timestamps[i], timestamps[i-1])
		}
	}
}

func TestUUIDv7_ZeroValue(t *testing.T) {
	// Test behavior with zero value UUID
	var zeroUUID UUIDv7

	// Marshal zero value
	jsonData, err := json.Marshal(zeroUUID)
	if err != nil {
		t.Fatalf("Failed to marshal zero UUID to JSON: %v", err)
	}
	expected := `"00000000-0000-0000-0000-000000000000"`
	if string(jsonData) != expected {
		t.Errorf("Expected JSON: %s, got: %s", expected, string(jsonData))
	}

	// Unmarshal zero value
	var unmarshaled UUIDv7
	err = json.Unmarshal([]byte(`"00000000-0000-0000-0000-000000000000"`), &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal zero UUID from JSON: %v", err)
	}
	if zeroUUID != unmarshaled {
		t.Errorf("Zero UUID changed during JSON round trip: original=%v, unmarshaled=%v", zeroUUID, unmarshaled)
	}
}

func TestParseUUID(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "valid UUID",
			input:   "123e4567-e89b-12d3-a456-426614174000",
			want:    "123e4567-e89b-12d3-a456-426614174000",
			wantErr: false,
		},
		{
			name:    "valid UUID with uppercase",
			input:   "123E4567-E89B-12D3-A456-426614174000",
			want:    "123e4567-e89b-12d3-a456-426614174000",
			wantErr: false,
		},
		{
			name:    "invalid format - wrong length",
			input:   "123e4567-e89b-12d3-a456-42661417400",
			wantErr: true,
		},
		{
			name:    "invalid format - missing hyphens",
			input:   "123e4567e89b12d3a456426614174000",
			wantErr: true,
		},
		{
			name:    "invalid format - wrong hyphen positions",
			input:   "123e456-7e89b-12d3-a456-426614174000",
			wantErr: true,
		},
		{
			name:    "invalid hex characters",
			input:   "123e4567-e89b-12d3-a456-42661417400g",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseUUID(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				} else if result.String() != tt.want {
					t.Errorf("Expected UUID: %s, got: %s", tt.want, result.String())
				}
			}
		})
	}
}
