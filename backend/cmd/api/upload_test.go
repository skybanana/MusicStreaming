package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"os/exec"
	"strconv"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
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

// TestDuplicateUpload은 동시에 제출된 동일 파일과 다른 파일의 등록 결과를 확인한다.
func TestDuplicateUpload(t *testing.T) {
	if os.Getenv("RUN_DB_TESTS") != "1" {
		t.Skip("RUN_DB_TESTS=1이 필요합니다")
	}
	_ = godotenv.Load("../../.env")
	config, err := pgx.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("DATABASE_URL") == "" {
		if v := os.Getenv("PG_HOST"); v != "" {
			config.Host = v
		}
		if v := os.Getenv("PG_PORT"); v != "" {
			n, err := strconv.ParseUint(v, 10, 16)
			if err != nil {
				t.Fatal(err)
			}
			config.Port = uint16(n)
		}
		if v := os.Getenv("PG_DATABASE"); v != "" {
			config.Database = v
		}
		if v := os.Getenv("PG_USER"); v != "" {
			config.User = v
		}
		if v := os.Getenv("PG_PASSWORD"); v != "" {
			config.Password = v
		}
	}
	db := stdlib.OpenDB(*config)
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TEMP TABLE songs (id text PRIMARY KEY, title text, artist text, status text, original_path text, original_sha256 text NOT NULL, is_duplicate boolean NOT NULL DEFAULT false); CREATE UNIQUE INDEX songs_original_sha256_key ON songs (original_sha256) WHERE NOT is_duplicate; CREATE TEMP TABLE upload_jobs (id text PRIMARY KEY, song_id text, status text, completed_stage text)`)
	if err != nil {
		t.Fatal(err)
	}
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(previous) })
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=0.1", "sample.wav").CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v %s", err, out)
	}
	audio, err := os.ReadFile("sample.wav")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			writer.WriteField("title", "title")
			writer.WriteField("artist", "artist")
			part, _ := writer.CreateFormFile("file", "test.wav")
			part.Write(audio)
			writer.Close()
			req := httptest.NewRequest("POST", "/api/songs", &body)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			res := httptest.NewRecorder()
			uploadSong(db, res, req)
			results <- res.Code
		}()
	}
	wg.Wait()
	close(results)
	counts := map[int]int{}
	for code := range results {
		counts[code]++
	}
	if counts[http.StatusAccepted] != 1 || counts[http.StatusConflict] != 1 {
		t.Fatalf("statuses: %v", counts)
	}
	audio[len(audio)-1] ^= 1
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	writer.WriteField("title", "title")
	writer.WriteField("artist", "artist")
	part, err := writer.CreateFormFile("file", "other.wav")
	if err != nil {
		t.Fatal(err)
	}
	part.Write(audio)
	writer.Close()
	req := httptest.NewRequest("POST", "/api/songs", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res := httptest.NewRecorder()
	uploadSong(db, res, req)
	if res.Code != http.StatusAccepted {
		t.Fatalf("different file: %d %s", res.Code, res.Body.String())
	}
	files, err := filepath.Glob("uploads/*")
	if err != nil || len(files) != 2 {
		t.Fatalf("files: %v, error: %v", files, err)
	}
	var songs, jobs int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM songs), (SELECT count(*) FROM upload_jobs)`).Scan(&songs, &jobs); err != nil || songs != 2 || jobs != 2 {
		t.Fatalf("songs: %d jobs: %d error: %v", songs, jobs, err)
	}
}
