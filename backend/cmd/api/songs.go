package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

type song struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Artist          string  `json:"artist"`
	DurationSeconds float64 `json:"duration_seconds"`
}

// songHLS는 준비된 곡의 HLS 재생목록과 세그먼트를 반환한다.
func songHLS(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if name != "index.m3u8" && !regexp.MustCompile(`^segment[0-9]+\.ts$`).MatchString(name) {
		http.NotFound(w, r)
		return
	}
	var status string
	var path sql.NullString
	err := db.QueryRowContext(r.Context(), "SELECT status, audio_path FROM songs WHERE id = $1", r.PathValue("id")).Scan(&status, &path)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, `{"error":{"code":"NOT_FOUND","message":"곡을 찾을 수 없습니다."}}`, 404)
		return
	}
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"곡을 조회할 수 없습니다."}}`, 500)
		return
	}
	if status != "READY" {
		http.Error(w, `{"error":{"code":"CONFLICT","message":"재생 준비가 되지 않았습니다."}}`, 409)
		return
	}
	file, err := os.Open(filepath.Join(path.String+".hls", name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 읽을 수 없습니다."}}`, 500)
		return
	}
	if name == "index.m3u8" {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	} else {
		w.Header().Set("Content-Type", "video/mp2t")
	}
	http.ServeContent(w, r, name, info.ModTime(), file)
}

// listSongs는 메타데이터가 완성된 재생 가능한 곡을 반환한다.
func listSongs(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	rows, err := db.QueryContext(r.Context(), "SELECT id, title, artist, duration_seconds FROM (SELECT id, title, artist, duration_seconds, created_at, row_number() OVER (PARTITION BY original_sha256 ORDER BY created_at, id) AS position FROM songs WHERE status = 'READY' AND btrim(title) <> '' AND btrim(artist) <> '' AND duration_seconds > 0 AND duration_seconds < 'Infinity'::float8 AND audio_path IS NOT NULL AND btrim(audio_path) <> '') ranked WHERE position = 1 ORDER BY created_at, id LIMIT 10 OFFSET $1", offset)
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"곡을 조회할 수 없습니다."}}`, 500)
		return
	}
	defer rows.Close()
	songs := []song{}
	for rows.Next() {
		var s song
		if err := rows.Scan(&s.ID, &s.Title, &s.Artist, &s.DurationSeconds); err != nil {
			http.Error(w, `{"error":{"code":"INTERNAL","message":"곡을 조회할 수 없습니다."}}`, 500)
			return
		}
		songs = append(songs, s)
	}
	if rows.Err() != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"곡을 조회할 수 없습니다."}}`, 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(songs)
}

// songAudio는 준비된 곡의 재생 파일을 Range 요청을 지원해 반환한다.
func songAudio(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	var status string
	var path sql.NullString
	err := db.QueryRowContext(r.Context(), "SELECT status, audio_path FROM songs WHERE id = $1", r.PathValue("id")).Scan(&status, &path)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, `{"error":{"code":"NOT_FOUND","message":"곡을 찾을 수 없습니다."}}`, 404)
		return
	}
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"곡을 조회할 수 없습니다."}}`, 500)
		return
	}
	if status != "READY" {
		http.Error(w, `{"error":{"code":"CONFLICT","message":"재생 준비가 되지 않았습니다."}}`, 409)
		return
	}
	file, err := os.Open(path.String)
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 읽을 수 없습니다."}}`, 500)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 읽을 수 없습니다."}}`, 500)
		return
	}
	w.Header().Set("Content-Type", "audio/mp4")
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}
