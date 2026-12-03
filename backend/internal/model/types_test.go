package model

import (
	"encoding/json"
	"testing"
	"time"
)

func TestIDJSONIsDecimalString(t *testing.T) {
	b, err := json.Marshal(ID(42))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `"42"` {
		t.Fatalf("ID JSON = %s", b)
	}
	var id ID
	if err := json.Unmarshal([]byte(`"99"`), &id); err != nil || id != 99 {
		t.Fatalf("unmarshal string id: %v %v", id, err)
	}
	if err := json.Unmarshal([]byte(`100`), &id); err != nil || id != 100 {
		t.Fatalf("unmarshal numeric id: %v %v", id, err)
	}
	if _, err := ParseID("abc"); err == nil {
		t.Fatal("invalid id accepted")
	}
}

func TestStringListScanValue(t *testing.T) {
	v, err := StringList{"a", "b"}.Value()
	if err != nil || v != `["a","b"]` {
		t.Fatalf("value = %v err=%v", v, err)
	}
	var list StringList
	if err := list.Scan(`["x","y"]`); err != nil || len(list) != 2 || list[1] != "y" {
		t.Fatalf("scan = %v err=%v", list, err)
	}
	if err := list.Scan(nil); err != nil || list != nil {
		t.Fatalf("nil scan = %v err=%v", list, err)
	}
}

func TestDateRendersCalendarDate(t *testing.T) {
	d := Date("2026-01-01")
	b, err := json.Marshal(d)
	if err != nil || string(b) != `"2026-01-01"` {
		t.Fatalf("date JSON = %s err=%v", b, err)
	}
	var scanned Date
	if err := scanned.Scan(time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if scanned != "2026-02-03" {
		t.Fatalf("scanned date = %q", scanned)
	}
	if err := scanned.Scan("2026-03-04T00:00:00Z"); err != nil || scanned != "2026-03-04" {
		t.Fatalf("string date = %q err=%v", scanned, err)
	}
}
