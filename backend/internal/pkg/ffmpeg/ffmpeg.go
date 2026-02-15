package ffmpeg

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type VideoInfo struct {
	Duration  string
	Width     int
	Height    int
	Bitrate   string
	CodecName string
}

type FFmpeg struct {
	path string
}

func NewFFmpeg(path string) *FFmpeg {
	return &FFmpeg{path: path}
}

func (f *FFmpeg) Transcode(inputPath, outputPath string) error {
	cmd := exec.Command(f.path, "-y", "-i", inputPath, outputPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("transcode failed: %w", err)
	}
	return nil
}

func (f *FFmpeg) GenerateThumbnail(inputPath, outputPath string, timePoint int) error {
	cmd := exec.Command(
		f.path,
		"-y",
		"-ss", fmt.Sprintf("%d", timePoint),
		"-i", inputPath,
		"-vframes", "1",
		outputPath,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("generate thumbnail failed: %w", err)
	}
	return nil
}

func (f *FFmpeg) GetVideoInfo(inputPath string) (*VideoInfo, error) {
	cmd := exec.Command(f.path, "-i", inputPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// ffmpeg -i returns non-zero; still parse output when possible.
		_ = err
	}

	videoInfo := &VideoInfo{}
	for _, line := range strings.Split(string(output), "\n") {
		if strings.Contains(line, "Duration:") {
			parts := strings.Fields(line)
			if len(parts) > 1 {
				videoInfo.Duration = strings.TrimSuffix(parts[1], ",")
			}
		}
		if strings.Contains(line, "Video:") {
			fields := strings.Fields(line)
			for _, field := range fields {
				if strings.Contains(field, "x") {
					parts := strings.Split(field, "x")
					if len(parts) == 2 {
						videoInfo.Width = atoi(parts[0])
						videoInfo.Height = atoi(strings.TrimSuffix(parts[1], ","))
						break
					}
				}
			}
		}
	}

	return videoInfo, nil
}

func (f *FFmpeg) Compress(inputPath, outputPath string) error {
	cmd := exec.Command(f.path, "-y", "-i", inputPath, "-b:v", "1M", outputPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("compress failed: %w", err)
	}
	return nil
}

func atoi(str string) int {
	var i int
	if _, err := fmt.Sscanf(str, "%d", &i); err != nil {
		return 0
	}
	return i
}
