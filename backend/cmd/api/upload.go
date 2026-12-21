package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// uploadSong은 음원 원본과 제목, 아티스트를 저장한다.
func uploadSong(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, `{"error":{"code":"RESOURCE_EXHAUSTED","message":"요청 크기가 너무 큽니다."}}`, http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, `{"error":{"code":"INVALID_ARGUMENT","message":"잘못된 업로드입니다."}}`, http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()
	title, artist := strings.TrimSpace(r.FormValue("title")), strings.TrimSpace(r.FormValue("artist"))
	source, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":{"code":"INVALID_ARGUMENT","message":"파일이 필요합니다."}}`, http.StatusBadRequest)
		return
	}
	defer source.Close()
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".wav" && ext != ".flac" && ext != ".mp3" && ext != ".ogg" {
		http.Error(w, `{"error":{"code":"INVALID_ARGUMENT","message":"지원하지 않는 형식입니다."}}`, http.StatusBadRequest)
		return
	}
	if err := os.MkdirAll("uploads", 0755); err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 저장할 수 없습니다."}}`, 500)
		return
	}
	file, err := os.CreateTemp("uploads", "original-*")
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 저장할 수 없습니다."}}`, 500)
		return
	}
	name := file.Name()
	saved := false
	defer func() {
		if !saved {
			os.Remove(name)
		}
	}()
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(file, hash), source)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"파일을 저장할 수 없습니다."}}`, 500)
		return
	}
	output, err := exec.CommandContext(r.Context(), "ffprobe", "-v", "error", "-select_streams", "a:0", "-show_entries", "stream=codec_name:stream_tags=title,artist:format=format_name:format_tags=title,artist", "-of", "json", name).Output()
	var probe struct {
		Streams []struct {
			Codec string            `json:"codec_name"`
			Tags  map[string]string `json:"tags"`
		} `json:"streams"`
		Format struct {
			Name string            `json:"format_name"`
			Tags map[string]string `json:"tags"`
		} `json:"format"`
	}
	if err != nil || json.Unmarshal(output, &probe) != nil || len(probe.Streams) == 0 || !strings.Contains(","+probe.Format.Name+",", ","+strings.TrimPrefix(ext, ".")+",") && !(ext == ".wav" && probe.Format.Name == "wav") {
		http.Error(w, `{"error":{"code":"INVALID_ARGUMENT","message":"읽을 수 없는 음원입니다."}}`, 400)
		return
	}
	for key, value := range probe.Streams[0].Tags {
		if strings.EqualFold(key, "title") && title == "" {
			title = strings.TrimSpace(value)
		}
		if strings.EqualFold(key, "artist") && artist == "" {
			artist = strings.TrimSpace(value)
		}
	}
	for key, value := range probe.Format.Tags {
		if strings.EqualFold(key, "title") && title == "" {
			title = strings.TrimSpace(value)
		}
		if strings.EqualFold(key, "artist") && artist == "" {
			artist = strings.TrimSpace(value)
		}
	}
	if title == "" || artist == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": map[string]string{"code": "MISSING_METADATA", "message": "없는 곡 정보를 입력해 주세요."}, "title": title, "artist": artist})
		return
	}
	id := strings.TrimPrefix(filepath.Base(name), "original-")
	tx, err := db.BeginTx(r.Context(), nil)
	if err == nil {
		defer tx.Rollback()
		_, err = tx.ExecContext(r.Context(), "INSERT INTO songs (id, title, artist, status, original_path, original_sha256) VALUES ($1, $2, $3, 'UPLOADED', $4, $5)", id, title, artist, name, hex.EncodeToString(hash.Sum(nil)))
	}
	if err == nil {
		_, err = tx.ExecContext(r.Context(), "INSERT INTO upload_jobs (id, song_id, status, completed_stage) VALUES ($1, $1, 'UPLOADED', 'ORIGINAL_SAVED')", id)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "songs_original_sha256_key" {
			http.Error(w, `{"error":{"code":"DUPLICATE_SONG","message":"이미 업로드된 음원 파일입니다."}}`, http.StatusConflict)
			return
		}
		http.Error(w, `{"error":{"code":"INTERNAL","message":"메타데이터를 저장할 수 없습니다."}}`, 500)
		return
	}
	saved = true
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"job_id": id, "song_id": id, "status": "UPLOADED"})
}
