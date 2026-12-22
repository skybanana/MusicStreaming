package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// TestTranscodeJob은 변환 성공, 중복 전달과 변환 실패의 DB 상태를 확인한다.
func TestTranscodeJob(t *testing.T) {
	if os.Getenv("RUN_DB_TESTS") != "1" || os.Getenv("DATABASE_URL") == "" {
		t.Skip("RUN_DB_TESTS=1과 DATABASE_URL이 필요합니다")
	}
	if runtime.GOOS == "windows" {
		t.Skip("테스트용 실행 파일은 Linux 셸을 사용합니다")
	}
	config, err := pgx.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	db := stdlib.OpenDB(*config)
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TEMP TABLE songs (id text PRIMARY KEY, status text, original_path text, audio_path text, duration_seconds double precision); CREATE TEMP TABLE upload_jobs (id text PRIMARY KEY, song_id text, status text, completed_stage text, error_message text)`)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "uploads"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"ffmpeg":  "#!/bin/sh\nfor arg in \"$@\"; do [ \"$arg\" = missing ] && exit 1; last=\"$arg\"; done\nprintf audio > \"$last\"\n",
		"ffprobe": "#!/bin/sh\nprintf '%s' '{\"streams\":[{\"codec_name\":\"aac\"}],\"format\":{\"duration\":\"2.0\"}}'\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0755); err != nil {
			t.Fatal(err)
		}
	}
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(previous) })
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, err = db.Exec(`INSERT INTO songs VALUES ('ok','UPLOADED','source',NULL,NULL), ('bad','UPLOADED','missing',NULL,NULL); INSERT INTO upload_jobs VALUES ('ok','ok','UPLOADED','ORIGINAL_SAVED',NULL), ('bad','bad','UPLOADED','ORIGINAL_SAVED',NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ id, expected string }{{"ok", "READY"}, {"ok", "READY"}, {"bad", "FAILED"}} {
		if err := transcodeJob(db, tc.id); err != nil {
			t.Fatal(err)
		}
		var songStatus, jobStatus string
		if err := db.QueryRow(`SELECT s.status,j.status FROM songs s JOIN upload_jobs j ON s.id=j.song_id WHERE j.id=$1`, tc.id).Scan(&songStatus, &jobStatus); err != nil {
			t.Fatal(err)
		}
		if songStatus != tc.expected || jobStatus != tc.expected {
			t.Fatalf("%s: song=%s job=%s", tc.id, songStatus, jobStatus)
		}
	}
	var duration float64
	if err := db.QueryRow(`SELECT duration_seconds FROM songs WHERE id='ok'`).Scan(&duration); err != nil || duration != 2 {
		t.Fatalf("재생 길이: %v, %v", duration, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "uploads", "audio-ok.m4a")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "uploads", "audio-ok.m4a.hls", "index.m3u8")); err != nil {
		t.Fatal(err)
	}
}

// TestPackageHLS는 실제 AAC 음원을 재인코딩 없이 HLS로 패키징한다.
func TestPackageHLS(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg가 필요합니다")
	}
	dir := t.TempDir()
	audio := filepath.Join(dir, "song.m4a")
	if output, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=8", "-c:a", "aac", audio).CombinedOutput(); err != nil {
		t.Fatalf("AAC 생성 실패: %v %s", err, output)
	}
	if err := packageHLS(context.Background(), audio); err != nil {
		t.Fatal(err)
	}
	playlist, err := os.ReadFile(filepath.Join(audio+".hls", "index.m3u8"))
	if err != nil || !strings.Contains(string(playlist), "segment0.ts") || !strings.Contains(string(playlist), "#EXT-X-ENDLIST") {
		t.Fatalf("재생목록 오류: %s %v", playlist, err)
	}
	if _, err := os.Stat(filepath.Join(audio+".hls", "segment0.ts")); err != nil {
		t.Fatal(err)
	}
	if err := packageHLS(context.Background(), audio); err != nil {
		t.Fatal(err)
	}
}
