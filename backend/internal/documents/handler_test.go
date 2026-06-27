package documents

import (
	"bytes"
	"testing"
)

func TestUploadEventShape(t *testing.T) {
	event := UploadEvent{Event: "document.uploaded", FileType: "pdf"}
	if event.Event != "document.uploaded" || event.FileType != "pdf" {
		t.Fatal("unexpected upload event")
	}
}

func TestValidateContent(t *testing.T) {
	tests := []struct {
		name string
		ext  string
		body []byte
		ok   bool
	}{
		{"pdf", "pdf", []byte("%PDF-1.7\n"), true},
		{"fake pdf", "pdf", []byte("plain text"), false},
		{"docx", "docx", []byte("PK\x03\x04data"), true},
		{"text", "txt", []byte("hello"), true},
		{"binary text", "txt", []byte{'a', 0, 'b'}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := validateContent(bytes.NewReader(test.body), test.ext)
			if (err == nil) != test.ok {
				t.Fatalf("err=%v ok=%v", err, test.ok)
			}
		})
	}
}
