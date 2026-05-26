package record

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/AlexxIT/go2rtc/internal/api"
)

func InitAPI() {
	api.HandleFunc("api/record/start", handleStart)
	api.HandleFunc("api/record/stop", handleStop)
	api.HandleFunc("api/record/status", handleStatus)
	api.HandleFunc("api/record/list", handleList)
	api.HandleFunc("api/record/files", handleFiles)
	api.HandleFunc("api/record/dates", handleDates)
	api.HandleFunc("api/record/delete", handleDelete)
	api.HandleFunc("api/record/play/", handlePlay)
}

func handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "", http.StatusBadRequest)
		return
	}
	cameraID := r.URL.Query().Get("camera")
	sourceURL := r.URL.Query().Get("url")
	if cameraID == "" || sourceURL == "" {
		http.Error(w, "camera and url required", http.StatusBadRequest)
		return
	}
	rec, err := StartRecording(cameraID, sourceURL)
	if err != nil {
		api.Error(w, err)
		return
	}
	api.ResponseJSON(w, rec)
}

func handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "", http.StatusBadRequest)
		return
	}
	cameraID := r.URL.Query().Get("camera")
	if err := StopRecording(cameraID); err != nil {
		api.Error(w, err)
		return
	}
	api.ResponseJSON(w, map[string]string{"status": "stopped"})
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	cameraID := r.URL.Query().Get("camera")
	if cameraID != "" {
		rec := GetRecording(cameraID)
		api.ResponseJSON(w, rec)
		return
	}
	api.ResponseJSON(w, ListRecordings())
}

func handleList(w http.ResponseWriter, r *http.Request) {
	api.ResponseJSON(w, ListRecordings())
}

func handleFiles(w http.ResponseWriter, r *http.Request) {
	cameraID := r.URL.Query().Get("camera")
	date := r.URL.Query().Get("date")
	if !isValidPathComponent(cameraID) || !isValidPathComponent(date) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	files, err := ListFiles(cameraID, date)
	if err != nil {
		api.Error(w, err)
		return
	}
	api.ResponseJSON(w, map[string]interface{}{
		"camera": cameraID,
		"date":   date,
		"files":  files,
	})
}

func handleDates(w http.ResponseWriter, r *http.Request) {
	cameraID := r.URL.Query().Get("camera")
	if !isValidPathComponent(cameraID) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	dates, err := ListDates(cameraID)
	if err != nil {
		api.Error(w, err)
		return
	}
	api.ResponseJSON(w, map[string]interface{}{
		"camera": cameraID,
		"dates":  dates,
	})
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "", http.StatusBadRequest)
		return
	}
	cameraID := r.URL.Query().Get("camera")
	date := r.URL.Query().Get("date")
	filename := r.URL.Query().Get("file")
	if !isValidPathComponent(cameraID) || !isValidPathComponent(date) || !isValidPathComponent(filename) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	if err := DeleteFile(cameraID, date, filename); err != nil {
		api.Error(w, err)
		return
	}
	api.ResponseJSON(w, map[string]string{"status": "deleted"})
}

func handlePlay(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/record/play/")
	if strings.Contains(path, "..") {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	filePath := filepath.Join(outputBase, path)

	// Verify path doesn't escape outputBase
	absBase, _ := filepath.Abs(outputBase)
	absTarget, _ := filepath.Abs(filePath)
	if !strings.HasPrefix(absTarget, absBase+string(filepath.Separator)) && absTarget != absBase {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	http.ServeFile(w, r, filePath)
}
