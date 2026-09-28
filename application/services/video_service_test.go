package services_test

import (
	"encoder/application/repositories"
	"encoder/application/services"
	"encoder/domain"
	"encoder/framework/database"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func newService(t *testing.T) (services.VideoService, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "videos")
	t.Setenv("LOCAL_STORAGE_PATH", root)
	service := services.NewVideoService()
	service.Video = &domain.Video{ID: "test-video", FilePath: "source.mp4"}
	return service, filepath.Join(root, service.Video.ID)
}

func TestVideoServiceDownload(t *testing.T) {
	service, path := newService(t)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.Equal(t, "/bucket/source.mp4", request.URL.Path)
		_, _ = writer.Write([]byte("video content"))
	}))
	defer server.Close()
	t.Setenv("STORAGE_EMULATOR_HOST", server.URL)

	require.NoError(t, service.Download("bucket"))
	content, err := os.ReadFile(path + ".mp4")
	require.NoError(t, err)
	require.Equal(t, "video content", string(content))
}

func TestVideoServiceDownloadFailure(t *testing.T) {
	service, path := newService(t)
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	t.Setenv("STORAGE_EMULATOR_HOST", server.URL)

	require.Error(t, service.Download("bucket"))
	require.NoFileExists(t, path+".mp4")
}

func installCommand(t *testing.T, name, script string) {
	t.Helper()
	directory := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(directory, name), []byte("#!/bin/sh\n"+script), 0755))
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestVideoServiceFragmentAndEncode(t *testing.T) {
	service, path := newService(t)
	capture := filepath.Join(t.TempDir(), "arguments")
	t.Setenv("CAPTURE_PATH", capture)
	installCommand(t, "mp4fragment", "printf '%s\\n' \"$@\" > \"$CAPTURE_PATH\"\n")
	require.NoError(t, service.Fragment())
	require.DirExists(t, path)
	arguments, err := os.ReadFile(capture)
	require.NoError(t, err)
	require.Equal(t, path+".mp4\n"+path+".frag\n", string(arguments))

	installCommand(t, "mp4dash", "printf '%s\\n' \"$@\" > \"$CAPTURE_PATH\"\n")
	for _, bentoPath := range []string{"", "/custom/bento4/bin"} {
		t.Setenv("BENTO4_BIN", bentoPath)
		require.NoError(t, service.Encode())
		arguments, err = os.ReadFile(capture)
		require.NoError(t, err)
		if bentoPath == "" {
			bentoPath = "/opt/bento4/bin"
		}
		require.Equal(t, path+".frag\n--use-segment-timeline\n-o\n"+path+"\n-f\n--exec-dir\n"+bentoPath+"\n", string(arguments))
	}
}

func TestVideoServiceCommandFailure(t *testing.T) {
	service, _ := newService(t)
	for _, command := range []string{"mp4fragment", "mp4dash"} {
		installCommand(t, command, "echo 'invalid video' >&2\nexit 1\n")
	}
	require.ErrorContains(t, service.Fragment(), "invalid video")
	require.ErrorContains(t, service.Encode(), "invalid video")
}

func TestVideoServiceFinish(t *testing.T) {
	service, path := newService(t)
	require.NoError(t, os.MkdirAll(path, 0755))
	for _, file := range []string{path + ".mp4", path + ".frag", filepath.Join(path, "stream.mpd")} {
		require.NoError(t, os.WriteFile(file, []byte("video"), 0644))
	}
	require.NoError(t, service.Finish())
	require.NoFileExists(t, path+".mp4")
	require.NoFileExists(t, path+".frag")
	require.NoDirExists(t, path)
	require.NoError(t, service.Finish())
}

func TestVideoServiceInsertVideo(t *testing.T) {
	service, _ := newService(t)
	db := database.NewDbTest()
	defer db.Close()
	service.VideoRepository = repositories.NewVideoRepository(db)
	service.Video.ID = ""
	require.NoError(t, service.InsertVideo())
	stored, err := service.VideoRepository.Find(service.Video.ID)
	require.NoError(t, err)
	require.Equal(t, service.Video.FilePath, stored.FilePath)
	require.NoError(t, db.Close())
	require.Error(t, service.InsertVideo())
}

func TestVideoServiceMissingConfiguration(t *testing.T) {
	service := services.NewVideoService()
	require.Error(t, service.Download("bucket"))
	require.Error(t, service.Fragment())
	require.Error(t, service.Encode())
	require.Error(t, service.Finish())
	require.Error(t, service.InsertVideo())
	service.Video = &domain.Video{ID: "video"}
	t.Setenv("LOCAL_STORAGE_PATH", "")
	require.Error(t, service.Finish())
	t.Setenv("LOCAL_STORAGE_PATH", t.TempDir())
	for _, id := range []string{"", ".", "..", "../outside", "/absolute"} {
		service.Video.ID = id
		require.Error(t, service.Finish())
	}
}
