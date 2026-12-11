// Package id128
package id128

import (
	"database/sql/driver"
	"encoding/binary"
	"encoding/hex"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type ID128 struct {
	High uint64
	Low  uint64
}

func (id ID128) Bytes() (val [16]byte) {
	binary.BigEndian.PutUint64(val[0:8], id.High)
	binary.BigEndian.PutUint64(val[8:16], id.Low)
	return
}

func (id ID128) Value() (driver.Value, error) {
	return id.Bytes(), nil
}

func (id *ID128) Scan(src any) error {
	if src == nil {
		*id = ID128{}
		return nil
	}

	switch v := src.(type) {
	case []byte:
		if len(v) != 16 {
			return fmt.Errorf("ID128: expected 16 bytes, got %d", len(v))
		}
		id.High = binary.BigEndian.Uint64(v[0:8])
		id.Low = binary.BigEndian.Uint64(v[8:16])
		return nil

	case string:
		return id.parseUUIDString(v)

	default:
		return fmt.Errorf("ID128: unsupported scan type %T", src)
	}
}

func (id *ID128) parseUUIDString(s string) error {
	var clean [32]byte
	if len(s) == 36 && s[8] == '-' && s[13] == '-' && s[18] == '-' && s[23] == '-' {
		copy(clean[0:8], s[0:8])
		copy(clean[8:12], s[9:13])
		copy(clean[12:16], s[14:18])
		copy(clean[16:20], s[19:23])
		copy(clean[20:32], s[24:36])
	} else if len(s) == 32 {
		copy(clean[:], s)
	} else {
		return fmt.Errorf("ID128: invalid string length %d", len(s))
	}

	var b [16]byte
	if _, err := hex.Decode(b[:], clean[:]); err != nil {
		return err
	}
	id.High = binary.BigEndian.Uint64(b[0:8])
	id.Low = binary.BigEndian.Uint64(b[8:16])
	return nil
}

func (ID128) GormDBDataType(db *gorm.DB, field *schema.Field) string {
	switch db.Name() {
	case "postgres":
		return "UUID" // Or "BYTEA" (without UUID formatting)
	case "mysql":
		return "BINARY(16)"
	case "sqlite":
		return "BLOB"
	default:
		return "BINARY(16)"
	}
}
