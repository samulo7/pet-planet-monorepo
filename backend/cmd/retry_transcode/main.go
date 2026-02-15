package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"strconv"
	"strings"

	"pet-planet/internal/config"
	"pet-planet/internal/database"
	"pet-planet/internal/model"
	appredis "pet-planet/internal/pkg/redis"
)

type retryTask struct {
	VideoID  uint64 `json:"video_id"`
	VideoURL string `json:"video_url"`
}

func main() {
	var (
		configDir      = flag.String("config-dir", "./config", "config directory path")
		statusArg      = flag.String("status", "3", "comma-separated transcode_status values to retry, e.g. 3 or 0,3")
		limit          = flag.Int("limit", 0, "max videos to enqueue, 0 means no limit")
		dryRun         = flag.Bool("dry-run", false, "preview without pushing tasks to redis")
		includeDeleted = flag.Bool("include-deleted", false, "include videos with status != 1")
		queueName      = flag.String("queue", "video:transcode:queue", "redis queue name")
	)
	flag.Parse()

	statuses, err := parseStatuses(*statusArg)
	if err != nil {
		log.Fatalf("invalid --status: %v", err)
	}

	cfg, err := config.LoadConfig(*configDir)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	db, err := database.InitDB(&cfg.Database)
	if err != nil {
		log.Fatalf("connect database failed: %v", err)
	}

	var videos []model.Video
	query := db.Select("id", "video_url", "transcode_status").Model(&model.Video{}).
		Where("transcode_status IN ?", statuses)
	if !*includeDeleted {
		query = query.Where("status = ?", 1)
	}
	if *limit > 0 {
		query = query.Limit(*limit)
	}
	if err := query.Order("id ASC").Find(&videos).Error; err != nil {
		log.Fatalf("query videos failed: %v", err)
	}

	fmt.Printf("matched videos: %d (status in %v)\n", len(videos), statuses)
	if len(videos) == 0 {
		return
	}

	for _, v := range videos {
		fmt.Printf("video_id=%d transcode_status=%d video_url=%s\n", v.ID, v.TranscodeStatus, v.VideoURL)
	}

	if *dryRun {
		fmt.Println("dry-run enabled: no task has been queued")
		return
	}

	redisAddr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	if err := appredis.Init(redisAddr, cfg.Redis.Password, cfg.Redis.DB); err != nil {
		log.Fatalf("init redis failed: %v", err)
	}

	ctx := context.Background()
	ok := 0
	fail := 0
	for _, v := range videos {
		task := retryTask{
			VideoID:  v.ID,
			VideoURL: v.VideoURL,
		}
		data, err := json.Marshal(task)
		if err != nil {
			fail++
			log.Printf("marshal task failed video_id=%d err=%v\n", v.ID, err)
			continue
		}
		if err := appredis.Client.LPush(ctx, *queueName, data).Err(); err != nil {
			fail++
			log.Printf("enqueue failed video_id=%d err=%v\n", v.ID, err)
			continue
		}
		ok++
	}

	fmt.Printf("enqueue finished: success=%d fail=%d queue=%s\n", ok, fail, *queueName)
}

func parseStatuses(s string) ([]int8, error) {
	if strings.TrimSpace(s) == "" {
		return nil, fmt.Errorf("empty status list")
	}

	parts := strings.Split(s, ",")
	result := make([]int8, 0, len(parts))
	seen := make(map[int8]struct{}, len(parts))
	for _, p := range parts {
		v, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("bad value %q", p)
		}
		if v < 0 || v > 3 {
			return nil, fmt.Errorf("status out of range %d", v)
		}
		s8 := int8(v)
		if _, exists := seen[s8]; exists {
			continue
		}
		seen[s8] = struct{}{}
		result = append(result, s8)
	}

	return result, nil
}
