package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// getJob은 업로드 작업의 진행 상태를 반환한다.
func getJob(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	var id, songID, status string
	var stage, message sql.NullString
	err := db.QueryRowContext(r.Context(), `SELECT id, song_id, status, completed_stage, error_message FROM upload_jobs WHERE id=$1`, r.PathValue("id")).Scan(&id, &songID, &status, &stage, &message)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, `{"error":{"code":"NOT_FOUND","message":"작업을 찾을 수 없습니다."}}`, 404)
		return
	}
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL","message":"작업을 조회할 수 없습니다."}}`, 500)
		return
	}
	var completedStage, jobError interface{}
	if stage.Valid {
		completedStage = stage.String
	}
	if message.Valid {
		jobError = map[string]string{"stage": "TRANSCODED", "code": "TRANSCODING_FAILED", "message": message.String}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"job_id": id, "song_id": songID, "status": status, "completed_stage": completedStage, "error": jobError})
}

// runWorker는 연결이 끊기면 다시 연결하며 DB의 대기 작업을 큐로 전달하고 처리한다.
func runWorker(db *sql.DB, url string) {
	for {
		if err := consumeJobs(db, url); err != nil {
			log.Println("워커 연결 종료:", err)
		}
		time.Sleep(3 * time.Second)
	}
}

// consumeJobs는 발행 확인을 받은 작업만 발행 완료로 기록하고 수동 확인으로 소비한다.
func consumeJobs(db *sql.DB, url string) error {
	conn, err := amqp.Dial(url)
	if err != nil {
		return err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	_, err = ch.QueueDeclare("transcode", true, false, false, false, nil)
	if err != nil {
		return err
	}
	if err = ch.Qos(1, 0, false); err != nil {
		return err
	}
	if err = ch.Confirm(false); err != nil {
		return err
	}
	confirmations := ch.NotifyPublish(make(chan amqp.Confirmation, 1))
	deliveries, err := ch.Consume("transcode", "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			var id string
			err := db.QueryRow(`SELECT id FROM upload_jobs WHERE status='UPLOADED' AND published=false ORDER BY id LIMIT 1`).Scan(&id)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			err = ch.PublishWithContext(ctx, "", "transcode", false, false, amqp.Publishing{DeliveryMode: amqp.Persistent, ContentType: "text/plain", Body: []byte(id)})
			if err != nil {
				cancel()
				return err
			}
			select {
			case confirm, ok := <-confirmations:
				if !ok || !confirm.Ack {
					cancel()
					return fmt.Errorf("작업 발행 확인 실패")
				}
			case <-ctx.Done():
				cancel()
				return fmt.Errorf("작업 발행 확인 시간 초과")
			}
			cancel()
			if _, err = db.Exec(`UPDATE upload_jobs SET published=true WHERE id=$1`, id); err != nil {
				return err
			}
		case delivery, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("소비 채널 종료")
			}
			if err := transcodeJob(db, string(delivery.Body)); err != nil {
				log.Println("작업 처리 오류:", err)
				delivery.Nack(false, true)
				return err
			}
			if err := delivery.Ack(false); err != nil {
				return err
			}
		}
	}
}

// packageHLS는 AAC 파일을 재인코딩 없이 HLS 재생목록과 세그먼트로 만든다.
func packageHLS(ctx context.Context, audioPath string) error {
	destination := audioPath + ".hls"
	if _, err := os.Stat(filepath.Join(destination, "index.m3u8")); err == nil {
		return nil
	}
	temp, err := os.MkdirTemp(filepath.Dir(audioPath), ".hls-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	err = exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-y", "-i", audioPath, "-vn", "-c:a", "copy", "-f", "hls", "-hls_time", "6", "-hls_playlist_type", "vod", "-hls_segment_filename", filepath.Join(temp, "segment%d.ts"), filepath.Join(temp, "index.m3u8")).Run()
	if err != nil {
		return err
	}
	if _, err = os.Stat(filepath.Join(temp, "index.m3u8")); err != nil {
		return err
	}
	return os.Rename(temp, destination)
}

// transcodeJob은 AAC와 HLS 파일을 생성하고 검증한 후 곡과 작업 상태를 갱신한다.
func transcodeJob(db *sql.DB, id string) error {
	var source, status string
	err := db.QueryRow(`SELECT s.original_path, j.status FROM upload_jobs j JOIN songs s ON s.id=j.song_id WHERE j.id=$1`, id).Scan(&source, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if status == "READY" || status == "FAILED" {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`UPDATE upload_jobs SET status='PROCESSING' WHERE id=$1`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE songs SET status='PROCESSING' WHERE id=(SELECT song_id FROM upload_jobs WHERE id=$1)`, id); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	temp := filepath.Join("uploads", "transcoded-"+id+".tmp.m4a")
	final := filepath.Join("uploads", "audio-"+id+".m4a")
	defer os.Remove(temp)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	err = exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-y", "-i", source, "-vn", "-c:a", "aac", "-movflags", "+faststart", temp).Run()
	var duration float64
	if err == nil {
		var output []byte
		output, err = exec.CommandContext(ctx, "ffprobe", "-v", "error", "-select_streams", "a:0", "-show_entries", "stream=codec_name:format=duration", "-of", "json", temp).Output()
		var probe struct {
			Streams []struct {
				Codec string `json:"codec_name"`
			} `json:"streams"`
			Format struct {
				Duration string `json:"duration"`
			} `json:"format"`
		}
		if err == nil {
			err = json.Unmarshal(output, &probe)
		}
		var durationErr error
		duration, durationErr = strconv.ParseFloat(probe.Format.Duration, 64)
		if err == nil && (len(probe.Streams) == 0 || probe.Streams[0].Codec != "aac" || durationErr != nil || duration <= 0 || math.IsNaN(duration) || math.IsInf(duration, 0)) {
			err = fmt.Errorf("변환 결과 검증 실패")
		}
	}
	if err == nil {
		err = os.Rename(temp, final)
	}
	if err == nil {
		err = packageHLS(ctx, final)
	}
	tx, dbErr := db.Begin()
	if dbErr != nil {
		return dbErr
	}
	defer tx.Rollback()
	if err != nil {
		log.Println("음원 변환 실패:", err)
		if _, dbErr = tx.Exec(`UPDATE upload_jobs SET status='FAILED', error_message='음원 변환에 실패했습니다.' WHERE id=$1`, id); dbErr != nil {
			return dbErr
		}
		if _, dbErr = tx.Exec(`UPDATE songs SET status='FAILED' WHERE id=(SELECT song_id FROM upload_jobs WHERE id=$1)`, id); dbErr != nil {
			return dbErr
		}
	} else {
		if _, dbErr = tx.Exec(`UPDATE songs SET status='READY', audio_path=$2, duration_seconds=$3 WHERE id=(SELECT song_id FROM upload_jobs WHERE id=$1)`, id, final, duration); dbErr != nil {
			return dbErr
		}
		if _, dbErr = tx.Exec(`UPDATE upload_jobs SET status='READY', completed_stage='REGISTERED', error_message=NULL WHERE id=$1`, id); dbErr != nil {
			return dbErr
		}
	}
	return tx.Commit()
}
