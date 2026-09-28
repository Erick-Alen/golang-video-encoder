package services

import (
	"context"
	"encoder/application/repositories"
	"encoder/domain"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"cloud.google.com/go/storage"
)

type VideoService struct {
	Video           *domain.Video
	VideoRepository repositories.VideoRepository
}

func NewVideoService() VideoService {
	return VideoService{}
}

func (service *VideoService) localPath() (string, error) {
	if service.Video == nil || service.Video.ID == "" {
		return "", errors.New("video with an ID is required")
	}
	if service.Video.ID == "." || service.Video.ID == ".." || strings.ContainsAny(service.Video.ID, `/\`) {
		return "", errors.New("video ID must be a single path component")
	}
	storagePath := os.Getenv("LOCAL_STORAGE_PATH")
	if storagePath == "" {
		return "", errors.New("LOCAL_STORAGE_PATH is required")
	}
	return filepath.Join(storagePath, service.Video.ID), nil
}

func (service *VideoService) Download(bucketName string) error {
	target, err := service.localPath()
	if err != nil {
		return err
	}
	if bucketName == "" || service.Video.FilePath == "" {
		return errors.New("bucket name and video file path are required")
	}
	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		return err
	}
	defer client.Close()

	reader, err := client.Bucket(bucketName).Object(service.Video.FilePath).NewReader(ctx)
	if err != nil {
		return err
	}
	defer reader.Close()

	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	file, err := os.Create(target + ".mp4")
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, reader)
	closeErr := file.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		return errors.Join(err, os.Remove(target+".mp4"))
	}
	log.Printf("Video %v was successfully downloaded", service.Video.ID)
	return nil
}

func (service *VideoService) Fragment() error {
	path, err := service.localPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(path, 0755); err != nil {
		return err
	}
	return runCommand("mp4fragment", path+".mp4", path+".frag")
}

func (service *VideoService) Encode() error {
	path, err := service.localPath()
	if err != nil {
		return err
	}
	bentoPath := os.Getenv("BENTO4_BIN")
	if bentoPath == "" {
		bentoPath = "/opt/bento4/bin"
	}
	return runCommand("mp4dash", path+".frag", "--use-segment-timeline", "-o", path, "-f", "--exec-dir", bentoPath)
}

func (service *VideoService) Finish() error {
	path, err := service.localPath()
	if err != nil {
		return err
	}
	var cleanupErr error
	for _, file := range []string{path + ".mp4", path + ".frag"} {
		if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
			cleanupErr = errors.Join(cleanupErr, err)
		}
	}
	return errors.Join(cleanupErr, os.RemoveAll(path))
}

func (service *VideoService) InsertVideo() error {
	if service.Video == nil || service.VideoRepository == nil {
		return errors.New("video and video repository are required")
	}
	_, err := service.VideoRepository.Insert(service.Video)
	return err
}

func runCommand(name string, args ...string) error {
	output, err := exec.Command(name, args...).CombinedOutput()
	if len(output) > 0 {
		log.Printf("Output: %s", output)
	}
	if err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(output)))
	}
	return nil
}
