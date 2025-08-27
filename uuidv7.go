package uuidv7

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"time"
)

// UUIDv7 is a custom UUID type that implements JSON marshaling/unmarshaling
type UUIDv7 [16]byte

/*
	 0                   1                   2                   3
	 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
	+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
	|                           unix_ts_ms                          |
	+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
	|          unix_ts_ms           |  ver  |  rand_a (12 bit seq)  |
	+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
	|var|                        rand_b                             |
	+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
	|                            rand_b                             |
	+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
*/

func GenerateRandomUuidV7() UUIDv7 {
	var uuid UUIDv7

	// First 48 bits: big-endian epoch time in milliseconds
	ts := time.Now().UnixMilli()
	binary.BigEndian.PutUint64(uuid[0:8], uint64(ts<<16))

	// Set the remaining 80 bits to random bytes
	rand.Read(uuid[6:])

	// Set UUID version to 7 (b0111)
	uuid[6] = (uuid[6] & 0x0F) | 0x70

	// Set UUID variant to b10xx per RFC4122 (and RFC9562)
	uuid[8] = (uuid[8] & 0x3F) | 0x80

	return uuid
}

func (u UUIDv7) MarshalJSON() ([]byte, error) {
	return []byte(`"` + u.String() + `"`), nil
}

func (u *UUIDv7) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return nil
	}

	parsedUUID, err := ParseUUID(str)
	if err != nil {
		return err
	}

	*u = parsedUUID
	return nil
}

// String returns the string representation of the UUID
func (u UUIDv7) String() string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		u[0:4], u[4:6], u[6:8], u[8:10], u[10:16])
}

// ParseUUID parses a UUID string and returns a UUIDv7
func ParseUUID(s string) (UUIDv7, error) {
	// UUID format: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return UUIDv7{}, fmt.Errorf("invalid UUID format")
	}

	var uuid UUIDv7
	for i, j := 0, 0; i < 16; i++ {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			j++
		}
		high := hexCharToByte(s[j])
		j++
		low := hexCharToByte(s[j])
		j++
		if high == 255 || low == 255 {
			return UUIDv7{}, fmt.Errorf("invalid hex character in UUID")
		}
		uuid[i] = high<<4 | low
	}
	return uuid, nil
}

// hexCharToByte converts a hex character to its byte value
func hexCharToByte(c byte) byte {
	switch {
	case '0' <= c && c <= '9':
		return c - '0'
	case 'a' <= c && c <= 'f':
		return c - 'a' + 10
	case 'A' <= c && c <= 'F':
		return c - 'A' + 10
	default:
		return 255
	}
}
