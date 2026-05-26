package record

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// Recording represents an active recording task
type Recording struct {
	CameraID  string    `json:"camera_id"`
	FilePath  string    `json:"file_path"`
	StartTime time.Time `json:"start_time"`
	cmd       *exec.Cmd
}

// Mode defines recording mode
type Mode string

const (
	ModeAlways Mode = "always"
	ModeEvent  Mode = "event"
	ModeTimer  Mode = "timer"
)

var (
	mu         sync.Mutex
	recordings = make(map[string]*Recording)
	outputBase = "./videos"
)

func Init(baseDir string) {
	if baseDir != "" {
		outputBase = baseDir
	}
	os.MkdirAll(outputBase, 0755)
}

func StartRecording(cameraID string, sourceURL string) (*Recording, error) {
	mu.Lock()
	defer mu.Unlock()

	if _, ok := recordings[cameraID]; ok {
		StopRecording(cameraID)
	}

	now := time.Now()
	dateDir := now.Format("2006-01-02")
	timeFile := now.Format("15-04-05")
	dir := filepath.Join(outputBase, cameraID, dateDir)
	os.MkdirAll(dir, 0755)

	filePath := filepath.Join(dir, timeFile+".mp4")

	cmd := exec.Command("ffmpeg",
		"-rtsp_transport", "tcp",
		"-i", sourceURL,
		"-c", "copy",
		"-f", "mp4",
		"-movflags", "frag_keyframe+empty_moov",
		"-y",
		filePath,
	)

	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start ffmpeg failed: %w", err)
	}

	r := &Recording{
		CameraID:  cameraID,
		FilePath:  filePath,
		StartTime: now,
		cmd:       cmd,
	}
	recordings[cameraID] = r

	go func() {
		cmd.Wait()
		mu.Lock()
		delete(recordings, cameraID)
		mu.Unlock()
	}()

	return r, nil
}

func StopRecording(cameraID string) error {
	mu.Lock()
	defer mu.Unlock()

	r, ok := recordings[cameraID]
	if !ok {
		return fmt.Errorf("camera %s not recording", cameraID)
	}

	if r.cmd != nil && r.cmd.Process != nil {
		r.cmd.Process.Signal(os.Interrupt)
		done := make(chan error, 1)
		go func() { done <- r.cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			r.cmd.Process.Kill()
		}
	}

	delete(recordings, cameraID)
	return nil
}

func GetRecording(cameraID string) *Recording {
	mu.Lock()
	defer mu.Unlock()
	return recordings[cameraID]
}

func ListRecordings() []*Recording {
	mu.Lock()
	defer mu.Unlock()
	var list []*Recording
	for _, r := range recordings {
		list = append(list, r)
	}
	return list
}

func ListFiles(cameraID string, date string) ([]string, error) {
	dir := filepath.Join(outputBase, cameraID, date)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".mp4" {
			files = append(files, e.Name())
		}
	}
	return files, nil
}

func ListDates(cameraID string) ([]string, error) {
	dir := filepath.Join(outputBase, cameraID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var dates []string
	for _, e := range entries {
		if e.IsDir() {
			dates = append(dates, e.Name())
		}
	}
	return dates, nil
}

func DeleteFile(cameraID, date, filename string) error {
	path := filepath.Join(outputBase, cameraID, date, filename)
	return os.Remove(path)
}
