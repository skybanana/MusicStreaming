package main

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// TestInvalidAudio는 손상된 음원을 저장하지 않고 거부하는지 확인한다.
func TestInvalidAudio(t *testing.T) {
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(previous) })
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	writer.WriteField("title", "title")
	writer.WriteField("artist", "artist")
	part, err := writer.CreateFormFile("file", "test.mp3")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte("not audio"))
	writer.Close()
	req := httptest.NewRequest("POST", "/api/songs", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res := httptest.NewRecorder()
	uploadSong(nil, res, req)
	if res.Code != 400 {
		t.Fatalf("status: %d body: %s", res.Code, res.Body.String())
	}
	files, err := filepath.Glob("uploads/*")
	if err != nil || len(files) != 0 {
		t.Fatalf("remaining files: %v, error: %v", files, err)
	}
}
