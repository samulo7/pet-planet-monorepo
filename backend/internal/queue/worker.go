package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"pet-planet/internal/pkg/ffmpeg"
	appredis "pet-planet/internal/pkg/redis"
	"pet-planet/internal/pkg/upload"
	"pet-planet/internal/repository"
)

type VideoTask struct {
	VideoID   uint64 `json:"video_id"`
	InputPath string `json:"input_path"`
	VideoURL  string `json:"video_url"`
}

func ensureTmpDir() {
	if err := os.MkdirAll("./tmp", os.ModePerm); err != nil {
		panic("create tmp dir failed: " + err.Error())
	}
}

func PushTask(task VideoTask) error {
	if appredis.Client == nil {
		return fmt.Errorf("redis client not initialized")
	}
	data, _ := json.Marshal(task)
	return appredis.Client.LPush(context.Background(), "video:transcode:queue", data).Err()
}

func StartWorker(videoRepo *repository.VideoRepository, uploader *upload.OSSUploader) {
	if appredis.Client == nil {
		log.Println("redis client not initialized; worker disabled")
		return
	}

	ff := ffmpeg.NewFFmpeg("ffmpeg")
	ctx := context.Background()
	ensureTmpDir()

	for {
		res, err := appredis.Client.BRPop(ctx, 0, "video:transcode:queue").Result()
		if err != nil {
			log.Println("[Worker] pop task failed:", err)
			continue
		}

		var task VideoTask
		if err := json.Unmarshal([]byte(res[1]), &task); err != nil {
			log.Printf("[Worker] parse task failed payload=%s err=%v\n", res[1], err)
			continue
		}
		if task.VideoID == 0 || task.VideoURL == "" {
			log.Printf("[Worker] invalid task: %+v\n", task)
			continue
		}

		log.Printf("[Worker] start task video_id=%d url=%s\n", task.VideoID, task.VideoURL)
		if err := videoRepo.UpdateTranscodeStatus(task.VideoID, 1); err != nil {
			log.Printf("[Worker] set transcode_status=1 failed video_id=%d err=%v\n", task.VideoID, err)
		}

		cleanup := func(paths ...string) {
			for _, p := range paths {
				if p == "" {
					continue
				}
				_ = os.Remove(p)
			}
		}

		objectKey := upload.ParseObjectKey(task.VideoURL)
		log.Printf("[Worker] download source video_id=%d object_key=%s\n", task.VideoID, objectKey)
		inputPath, err := uploader.Download(objectKey, "./tmp")
		if err != nil {
			log.Printf("[Worker] download failed video_id=%d object_key=%s err=%v\n", task.VideoID, objectKey, err)
			_ = videoRepo.UpdateTranscodeStatus(task.VideoID, 3)
			continue
		}
		log.Printf("[Worker] download success video_id=%d input=%s\n", task.VideoID, inputPath)

		outputPath := fmt.Sprintf("./tmp/%d_transcoded.mp4", task.VideoID)
		coverPath := fmt.Sprintf("./tmp/%d_cover.png", task.VideoID)
		cleanup(outputPath, coverPath)

		if err := ff.Transcode(inputPath, outputPath); err != nil {
			log.Printf("[Worker] transcode failed video_id=%d input=%s output=%s err=%v\n", task.VideoID, inputPath, outputPath, err)
			_ = videoRepo.UpdateTranscodeStatus(task.VideoID, 3)
			cleanup(inputPath, outputPath, coverPath)
			continue
		}
		log.Printf("[Worker] transcode success video_id=%d output=%s\n", task.VideoID, outputPath)

		transcodedURL, err := uploader.UploadFile(outputPath, fmt.Sprintf("videos/%d_transcoded.mp4", task.VideoID), "video/mp4")
		if err != nil {
			log.Printf("[Worker] upload transcoded video failed video_id=%d path=%s err=%v\n", task.VideoID, outputPath, err)
			_ = videoRepo.UpdateTranscodeStatus(task.VideoID, 3)
			cleanup(inputPath, outputPath, coverPath)
			continue
		}
		log.Printf("[Worker] upload transcoded video success video_id=%d url=%s\n", task.VideoID, transcodedURL)

		if err := ff.GenerateThumbnail(outputPath, coverPath, 2); err != nil {
			log.Printf("[Worker] generate cover failed video_id=%d input=%s cover=%s err=%v\n", task.VideoID, outputPath, coverPath, err)
			_ = videoRepo.UpdateTranscodeStatus(task.VideoID, 3)
			cleanup(inputPath, outputPath, coverPath)
			continue
		}
		log.Printf("[Worker] generate cover success video_id=%d cover=%s\n", task.VideoID, coverPath)

		coverURL, err := uploader.UploadFile(coverPath, fmt.Sprintf("videos/%d_cover.png", task.VideoID), "image/png")
		if err != nil {
			log.Printf("[Worker] upload cover failed video_id=%d path=%s err=%v\n", task.VideoID, coverPath, err)
			_ = videoRepo.UpdateTranscodeStatus(task.VideoID, 3)
			cleanup(inputPath, outputPath, coverPath)
			continue
		}
		log.Printf("[Worker] upload cover success video_id=%d url=%s\n", task.VideoID, coverURL)

		if err := videoRepo.UpdateTranscodeResult(task.VideoID, transcodedURL, coverURL, 0, 0, 0, 0); err != nil {
			log.Printf("[Worker] update transcode result failed video_id=%d err=%v\n", task.VideoID, err)
			_ = videoRepo.UpdateTranscodeStatus(task.VideoID, 3)
			cleanup(inputPath, outputPath, coverPath)
			continue
		}

		cleanup(inputPath, outputPath, coverPath)
		log.Printf("[Worker] task finished video_id=%d\n", task.VideoID)
	}
}
