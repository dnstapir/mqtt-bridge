package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestLoggingDebugNoPanic(t *testing.T) {
	var tests = []struct {
		name    string
		indata1 bool
		indata2 bool
	}{
		{"true-true", true, true},
		{"true-false", true, false},
		{"false-true", false, true},
		{"true-true", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := Create(tt.indata1, tt.indata2)
			l.Debug("nothing")
		})
	}
}

func TestLoggingInfoNoPanic(t *testing.T) {
	var tests = []struct {
		name    string
		indata1 bool
		indata2 bool
	}{
		{"true-true", true, true},
		{"true-false", true, false},
		{"false-true", false, true},
		{"true-true", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := Create(tt.indata1, tt.indata2)
			l.Info("nothing")
		})
	}
}

func TestLoggingWarningNoPanic(t *testing.T) {
	var tests = []struct {
		name    string
		indata1 bool
		indata2 bool
	}{
		{"true-true", true, true},
		{"true-false", true, false},
		{"false-true", false, true},
		{"true-true", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := Create(tt.indata1, tt.indata2)
			l.Warning("nothing")
		})
	}
}

func TestLoggingErrorNoPanic(t *testing.T) {
	var tests = []struct {
		name    string
		indata1 bool
		indata2 bool
	}{
		{"true-true", true, true},
		{"true-false", true, false},
		{"false-true", false, true},
		{"true-true", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := Create(tt.indata1, tt.indata2)
			l.Error("nothing")
		})
	}
}

func TestLoggingFormat(t *testing.T) {
	var tests = []struct {
		name           string
		indata_fmtstr  string
		indata_varargs []any
		expected       string
	}{
		{"NO_VARARGS", "hello", []any{}, "hello"},
		{"NIL_VARARGS", "hello", nil, "hello"},
		{"ONE_VARARGS", "hello %s", []any{"world"}, "hello world"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := format(tt.indata_fmtstr, tt.indata_varargs)
			if got != tt.expected {
				t.Fatalf("got %s, expected %s", got, tt.expected)
			}
		})
	}
}

func TestInfoStructuredAndFormatted(t *testing.T) {
	var buf bytes.Buffer
	l := logger{logger: slog.New(slog.NewJSONHandler(&buf, nil))}
	const keyID = "edge%01.example"
	const msg = "Key not found in cache, contacting nodeman"
	l.Info(msg, slog.String("key_id", keyID))
	l.Info("Subscribed to %d topics", 2)

	dec := json.NewDecoder(&buf)
	for _, want := range []struct{ msg, keyID string }{{msg, keyID}, {"Subscribed to 2 topics", ""}} {
		var entry struct {
			Msg   string
			KeyID string `json:"key_id"`
		}
		if err := dec.Decode(&entry); err != nil {
			t.Fatal(err)
		}
		if entry.Msg != want.msg || entry.KeyID != want.keyID {
			t.Errorf("got %+v, want %+v", entry, want)
		}
	}
}
