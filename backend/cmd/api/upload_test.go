package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// TestUploadOriginal은 업로드한 파일의 저장과 잘못된 형식의 거부를 확인한다.
func TestUploadOriginal(t *testing.T) {
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(previous) })
	for _, tc := range []struct {
		name   string
		data   []byte
		status int
	}{
		{"wav", []byte("RIFF\x04\x00\x00\x00WAVEaudio"), 201},
		{"invalid", []byte("not a wave file"), 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			part, err := writer.CreateFormFile("file", "test.wav")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(tc.data); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest("POST", "/api/uploads", &body)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			res := httptest.NewRecorder()
			newRouter().ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("status: %d, body: %s", res.Code, res.Body.String())
			}
			if tc.status == 201 {
				var result map[string]string
				if err := json.Unmarshal(res.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filepath.Join("uploads", result["id"]))
				if err != nil || !bytes.Equal(data, tc.data) {
					t.Fatalf("stored data: %q, error: %v", data, err)
				}
			}
		})
	}
}
