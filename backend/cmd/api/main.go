package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

// main은 데이터베이스에 연결하고 HTTP 서버를 실행한다.
func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(".env 파일을 읽을 수 없습니다: ", err)
	}
	config, err := pgx.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if os.Getenv("DATABASE_URL") == "" {
		if value := os.Getenv("PG_HOST"); value != "" {
			config.Host = value
		}
		if value := os.Getenv("PG_PORT"); value != "" {
			port, err := strconv.ParseUint(value, 10, 16)
			if err != nil {
				log.Fatal("잘못된 PG_PORT")
			}
			config.Port = uint16(port)
		}
		if value := os.Getenv("PG_DATABASE"); value != "" {
			config.Database = value
		}
		if value := os.Getenv("PG_USER"); value != "" {
			config.User = value
		}
		if value := os.Getenv("PG_PASSWORD"); value != "" {
			config.Password = value
		}
	}
	db := stdlib.OpenDB(*config)
	db.SetMaxOpenConns(50)
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	// 기존 곡의 해시를 채우고 중복 파일의 대표 곡에 고유 제약을 적용한다.
	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}
	if _, err = tx.Exec(`LOCK TABLE songs IN ACCESS EXCLUSIVE MODE`); err != nil {
		log.Fatal(err)
	}
	if _, err = tx.Exec(`ALTER TABLE songs ADD COLUMN IF NOT EXISTS original_sha256 text`); err != nil {
		log.Fatal(err)
	}
	if _, err = tx.Exec(`ALTER TABLE songs ADD COLUMN IF NOT EXISTS duration_seconds double precision`); err != nil {
		log.Fatal(err)
	}
	if _, err = tx.Exec(`ALTER TABLE songs ADD COLUMN IF NOT EXISTS is_duplicate boolean NOT NULL DEFAULT false`); err != nil {
		log.Fatal(err)
	}
	if _, err = tx.Exec(`DROP INDEX IF EXISTS songs_original_sha256_key`); err != nil {
		log.Fatal(err)
	}
	rows, err := tx.Query(`SELECT id, original_path FROM songs WHERE original_sha256 IS NULL ORDER BY (status = 'READY') DESC, created_at, id`)
	if err != nil {
		log.Fatal(err)
	}
	type original struct{ id, path string }
	var originals []original
	for rows.Next() {
		var item original
		if err := rows.Scan(&item.id, &item.path); err != nil {
			log.Fatal(err)
		}
		originals = append(originals, item)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	rows.Close()
	for _, item := range originals {
		file, err := os.Open(item.path)
		if err != nil {
			log.Fatalf("기존 곡 %s의 원본을 읽을 수 없습니다: %v", item.id, err)
		}
		hash := sha256.New()
		_, err = io.Copy(hash, file)
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			log.Fatalf("기존 곡 %s의 원본을 읽을 수 없습니다", item.id)
		}
		if _, err := tx.Exec(`UPDATE songs SET original_sha256=$1 WHERE id=$2`, hex.EncodeToString(hash.Sum(nil)), item.id); err != nil {
			log.Fatal(err)
		}
	}
	if _, err := tx.Exec(`WITH ranked AS (SELECT id, row_number() OVER (PARTITION BY original_sha256 ORDER BY (status = 'READY') DESC, created_at, id) AS position FROM songs) UPDATE songs SET is_duplicate = (ranked.position > 1) FROM ranked WHERE songs.id = ranked.id`); err != nil {
		log.Fatal(err)
	}
	if _, err := tx.Exec(`ALTER TABLE songs ALTER COLUMN original_sha256 SET NOT NULL`); err != nil {
		log.Fatal(err)
	}
	if _, err := tx.Exec(`CREATE UNIQUE INDEX songs_original_sha256_key ON songs (original_sha256) WHERE NOT is_duplicate`); err != nil {
		log.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	// 기존 READY 곡은 보관된 변환 파일에서 재생 길이를 채운다.
	rows, err = db.Query(`SELECT id, audio_path FROM songs WHERE status='READY' AND duration_seconds IS NULL AND audio_path IS NOT NULL`)
	if err != nil {
		log.Fatal(err)
	}
	var audioFiles []original
	for rows.Next() {
		var item original
		if err := rows.Scan(&item.id, &item.path); err != nil {
			log.Fatal(err)
		}
		audioFiles = append(audioFiles, item)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	rows.Close()
	for _, item := range audioFiles {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		output, probeErr := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", item.path).Output()
		cancel()
		duration, parseErr := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
		if probeErr != nil || parseErr != nil || duration <= 0 || math.IsNaN(duration) || math.IsInf(duration, 0) {
			log.Printf("기존 곡 %s의 재생 길이를 읽을 수 없습니다", item.id)
			continue
		}
		if _, err := db.Exec(`UPDATE songs SET duration_seconds=$1 WHERE id=$2 AND duration_seconds IS NULL`, duration, item.id); err != nil {
			log.Fatal(err)
		}
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS upload_jobs (id text PRIMARY KEY, song_id text NOT NULL REFERENCES songs(id), status text NOT NULL, completed_stage text, error_message text, published boolean NOT NULL DEFAULT false)`); err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE upload_jobs SET status='UPLOADED', published=false WHERE status IN ('UPLOADED', 'PROCESSING')`); err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE songs SET status='UPLOADED' WHERE id IN (SELECT song_id FROM upload_jobs WHERE status='UPLOADED')`); err != nil {
		log.Fatal(err)
	}
	go runWorker(db, os.Getenv("RABBITMQ_URL"))
	port := os.Getenv("PORT")
	if port == "" {
		port = "18080"
	}
	log.Printf("HTTP 서버 포트: %s", port)
	log.Fatal(http.ListenAndServe(":"+port, newRouter(db)))
}
