# Process a video

[`VideoService`](../application/services/video_service.go) packages an MP4 object from Google Cloud Storage as MPEG-DASH output in a local directory.

## Configure the service

1. Set `LOCAL_STORAGE_PATH` to a writable working directory.
2. Configure Google Cloud Application Default Credentials with read access to the source object. To use a local credentials file, set `GOOGLE_APPLICATION_CREDENTIALS` to its absolute path.
3. Install Bento4 and put `mp4fragment` and `mp4dash` on `PATH`. If the Bento4 binaries are outside `/opt/bento4/bin`, set `BENTO4_BIN` to their directory so `mp4dash` can find its helper executables.

Use [`.env.example`](../.env.example) as a reference for local configuration. Export the settings in the process that calls the service.

## Download and package the MP4

Create a service with `NewVideoService()`. Set `service.Video` to a video with an `ID` and a `FilePath`. Use a single path component for the ID and the source object's key for `FilePath`.

Call the methods in order and handle the error from each step before continuing.

| Method | Result |
| --- | --- |
| `Download(bucketName)` | Reads the object from the named bucket and writes `<id>.mp4` under `LOCAL_STORAGE_PATH`. |
| `Fragment()` | Runs `mp4fragment` to write `<id>.frag`. |
| `Encode()` | Runs `mp4dash` to write the manifest and segments to the `<id>/` directory. |
| `Finish()` | Removes the downloaded MP4, the fragmented file, and the DASH output directory. |

Copy the DASH output to its destination before calling `Finish()`. To store the video record, use a UUID for the video ID, set `VideoRepository` to a repository with an open database connection, and call `InsertVideo()`.

## Run the integration test

Create `application/use_cases/.env` for the cloud-backed test. Set `GOOGLE_STORAGE_BUCKET_NAME` to a test bucket that contains an object named `convite.mp4`. Use absolute paths for the credentials file and working directory because the test runs from `application/use_cases/`.

```sh
go test ./application/use_cases -run '^TestVideoDownload$'
```

The test downloads, fragments, packages, and removes the local files. The repository's [Dockerfile](../Dockerfile) defines a legacy environment for Bento4 and FFmpeg. Use the host setup above because the Go 1.17 container image predates the module's Go 1.25 requirement.
