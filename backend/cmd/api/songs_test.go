package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

// TestSongsAPI는 PostgreSQL의 곡 목록과 전체 및 부분 음원 응답을 확인한다.
func TestSongsAPI(t *testing.T) {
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
	_, err = db.Exec(`CREATE TEMP TABLE songs (id text, title text, artist text, status text, audio_path text, duration_seconds double precision, original_sha256 text, created_at timestamptz DEFAULT now())`)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "song.m4a")
	if err := os.WriteFile(path, []byte("0123456789"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path+".hls", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path+".hls", "index.m3u8"), []byte("#EXTM3U\nsegment0.ts\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path+".hls", "segment0.ts"), []byte("segment"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO songs (id,title,artist,status,audio_path,duration_seconds,original_sha256) VALUES ('ready','Title','Artist','READY',$1,247.5,'a'), ('duplicate','Duplicate','Artist','UPLOADED',NULL,NULL,'a'), ('pending','Pending','Artist','UPLOADED',NULL,NULL,'b'), ('missing-file','Missing','Artist','READY','missing.m4a',NULL,'c'), ('incomplete','Incomplete','','READY',$1,10,'d')`, path)
	if err != nil {
		t.Fatal(err)
	}
	router := newRouter(db)
	list := httptest.NewRecorder()
	router.ServeHTTP(list, httptest.NewRequest("GET", "/api/songs", nil))
	var songs []song
	if list.Code != http.StatusOK || json.Unmarshal(list.Body.Bytes(), &songs) != nil || len(songs) != 1 || songs[0].ID != "ready" || songs[0].DurationSeconds != 247.5 {
		t.Fatalf("list: %d %s", list.Code, list.Body.String())
	}
	for _, item := range songs {
		if item.ID == "duplicate" {
			t.Fatal("재생 가능한 중복 곡 대신 대기 중인 곡이 표시됨")
		}
	}
	for _, tc := range []struct {
		id, rangeHeader    string
		code               int
		body, contentRange string
	}{
		{"ready", "", 200, "0123456789", ""},
		{"ready", "bytes=2-5", 206, "2345", "bytes 2-5/10"},
		{"pending", "", 409, "", ""},
		{"absent", "", 404, "", ""},
		{"missing-file", "", 500, "", ""},
	} {
		req := httptest.NewRequest("GET", "/api/songs/"+tc.id+"/audio", nil)
		if tc.rangeHeader != "" {
			req.Header.Set("Range", tc.rangeHeader)
		}
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != tc.code {
			t.Errorf("%s: status %d", tc.id, res.Code)
			continue
		}
		if tc.body != "" && (res.Body.String() != tc.body || res.Header().Get("Content-Type") != "audio/mp4" || res.Header().Get("Content-Range") != tc.contentRange || res.Header().Get("Accept-Ranges") != "bytes") {
			t.Errorf("%s: body %q headers %v", tc.id, res.Body.String(), res.Header())
		}
	}
	for _, tc := range []struct {
		path              string
		code              int
		contentType, body string
	}{
		{"/api/songs/ready/hls/index.m3u8", 200, "application/vnd.apple.mpegurl", "#EXTM3U\nsegment0.ts\n"},
		{"/api/songs/ready/hls/segment0.ts", 200, "video/mp2t", "segment"},
		{"/api/songs/ready/hls/segment1.ts", 404, "", ""},
		{"/api/songs/ready/hls/other.ts", 404, "", ""},
		{"/api/songs/pending/hls/index.m3u8", 409, "", ""},
		{"/api/songs/absent/hls/index.m3u8", 404, "", ""},
	} {
		res := httptest.NewRecorder()
		router.ServeHTTP(res, httptest.NewRequest("GET", tc.path, nil))
		if res.Code != tc.code || (tc.body != "" && (res.Body.String() != tc.body || res.Header().Get("Content-Type") != tc.contentType)) {
			t.Errorf("%s: status=%d body=%q headers=%v", tc.path, res.Code, res.Body.String(), res.Header())
		}
	}
}
