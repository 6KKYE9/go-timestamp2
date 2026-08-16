package timestamp2

import (
	"strings"
	"testing"
)

func TestConvertUnix(t *testing.T) {
	out, err := Convert("1700000000")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(out, "秒级:     1700000000") {
		t.Errorf("missing unix: %s", out)
	}
}

func TestConvertRFC(t *testing.T) {
	out, err := Convert("2023-11-14T22:13:20Z")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(out, "1700000000") {
		t.Errorf("rfc did not yield expected ts: %s", out)
	}
}

func TestConvertFail(t *testing.T) {
	if _, err := Convert("not-a-time"); err == nil {
		t.Error("expected error for junk input")
	}
}
