package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const bucket = "hls-streams"

type videoRow struct {
	id, master, duration, thumbnail string
}

func main() {
	apply := flag.Bool("apply", false, "Write missing metadata. The default is dry-run.")
	videoID := flag.String("video", "", "Process only this video ID.")
	flag.Parse()
	if err := run(context.Background(), *apply, *videoID); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, apply bool, videoID string) error {
	pool, err := pgxpool.New(ctx, os.Getenv("PG_URL"))
	if err != nil {
		return errors.New("invalid PostgreSQL configuration")
	}
	defer pool.Close()

	store, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{
		Creds:  credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""),
		Secure: os.Getenv("MINIO_USE_SSL") == "true",
	})
	if err != nil {
		return errors.New("invalid MinIO configuration")
	}
	rows, err := pool.Query(ctx, `SELECT id::text, hls_url, COALESCE(duration,''), COALESCE(thumbnail_url,'')
		FROM videos WHERE status='complete' AND hls_url<>'' AND ($1='' OR id::text=$1)
		AND (COALESCE(duration,'')='' OR COALESCE(thumbnail_url,'')='') ORDER BY id`, videoID)
	if err != nil {
		return fmt.Errorf("list videos: %w", err)
	}
	videos, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (videoRow, error) {
		var v videoRow
		err := row.Scan(&v.id, &v.master, &v.duration, &v.thumbnail)
		return v, err
	})
	if err != nil {
		return err
	}
	failed := 0
	for _, v := range videos {
		bounded, cancel := context.WithTimeout(ctx, time.Minute)
		err := backfill(bounded, pool, store, v, apply)
		cancel()
		if err != nil {
			log.Printf("%s: %v", v.id, err)
			failed++
		}
	}
	fmt.Printf("apply=%t videos=%d failures=%d\n", apply, len(videos), failed)
	if failed != 0 {
		return fmt.Errorf("%d videos could not be processed", failed)
	}
	return nil
}

func backfill(ctx context.Context, pool *pgxpool.Pool, store *minio.Client, v videoRow, apply bool) error {
	prefix := "videos/" + v.id + "/"
	if v.master != "/"+bucket+"/"+prefix+"master.m3u8" {
		return errors.New("unsupported HLS master path")
	}
	master, err := readPlaylist(ctx, store, prefix+"master.m3u8")
	if err != nil {
		return err
	}
	variant := firstMediaFile(master, ".m3u8")
	if variant == "" {
		return errors.New("master has no local variant playlist")
	}
	playlist, err := readPlaylist(ctx, store, prefix+variant)
	if err != nil {
		return err
	}

	duration := ""
	if v.duration == "" {
		seconds, err := playlistDuration(playlist)
		if err != nil {
			return err
		}
		duration = entity.FormatVideoDuration(seconds)
	}
	firstSegment := ""
	if v.thumbnail == "" {
		firstSegment = firstMediaFile(playlist, ".ts")
		if firstSegment == "" {
			return errors.New("variant has no local MPEG-TS segment")
		}
	}
	fmt.Printf("%s duration=%q thumbnail=%t\n", v.id, duration, firstSegment != "")
	if !apply {
		return nil
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var current videoRow
	err = tx.QueryRow(ctx, `SELECT hls_url, COALESCE(duration,''), COALESCE(thumbnail_url,'')
		FROM videos WHERE id=$1 AND status='complete' FOR UPDATE`, v.id).
		Scan(&current.master, &current.duration, &current.thumbnail)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && current.master != v.master) {
		return nil
	}
	if err != nil {
		return err
	}

	thumbnail := ""
	if firstSegment != "" && current.thumbnail == "" {
		if err := generateThumbnail(ctx, store, prefix, firstSegment); err != nil {
			return err
		}
		thumbnail = entity.AutoThumbnailPath(v.id)
	}
	_, err = tx.Exec(ctx, `UPDATE videos SET
		duration=COALESCE(NULLIF(duration,''), NULLIF($2,''), ''),
		thumbnail_url=COALESCE(NULLIF(thumbnail_url,''), NULLIF($3,''), '')
		WHERE id=$1`, v.id, duration, thumbnail)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func readPlaylist(ctx context.Context, store *minio.Client, key string) (string, error) {
	obj, err := store.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return "", err
	}
	defer obj.Close()
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(obj, limit+1))
	if err == nil && len(data) > limit {
		err = errors.New("playlist exceeds size limit")
	}
	return string(data), err
}

func firstMediaFile(playlist, extension string) string {
	for _, line := range strings.Split(playlist, "\n") {
		name := strings.TrimSpace(line)
		if !strings.HasPrefix(name, "#") && path.Base(name) == name &&
			!strings.ContainsAny(name, "\\:%?#") && strings.HasSuffix(name, extension) {
			return name
		}
	}
	return ""
}

func playlistDuration(playlist string) (int, error) {
	total := 0.0
	for _, line := range strings.Split(playlist, "\n") {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "#EXTINF:")
		if !ok {
			continue
		}
		number, _, _ := strings.Cut(value, ",")
		seconds, err := strconv.ParseFloat(number, 64)
		if err != nil || math.IsNaN(seconds) || seconds <= 0 {
			return 0, errors.New("invalid segment duration")
		}
		total += seconds
	}
	if total <= 0 || total > math.MaxInt32 {
		return 0, errors.New("invalid playlist duration")
	}
	return int(math.Ceil(total)), nil
}

func generateThumbnail(ctx context.Context, store *minio.Client, prefix, firstSegment string) error {
	dir, err := os.MkdirTemp("", "pipevid-backfill-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	input, output := filepath.Join(dir, "first.ts"), filepath.Join(dir, "thumbnail.jpg")
	if err := store.FGetObject(ctx, bucket, prefix+firstSegment, input, minio.GetObjectOptions{}); err != nil {
		return err
	}
	ffmpeg := os.Getenv("FFMPEG_PATH")
	if ffmpeg == "" {
		ffmpeg = "ffmpeg"
	}
	if err := exec.CommandContext(ctx, ffmpeg, "-nostdin", "-v", "error", "-i", input,
		"-map", "0:v:0", "-frames:v", "1", "-vf", "scale='min(640,iw)':-2",
		"-threads", "1", "-update", "1", output).Run(); err != nil {
		return fmt.Errorf("extract thumbnail: %w", err)
	}
	_, err = store.FPutObject(ctx, bucket, prefix+"thumbnail.jpg", output, minio.PutObjectOptions{ContentType: "image/jpeg"})
	return err
}
