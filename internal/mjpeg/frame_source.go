package mjpeg

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/AlexxIT/go2rtc/internal/api/ws"
)

// FrameSource extracts individual JPEG frames from an MJPEG HTTP stream
// and pushes them to WebSocket clients via ws.SendFrame.
type FrameSource struct {
	cameraID string
	url      string
	running  bool
	mu       sync.Mutex
	cancel   chan struct{}
}

func NewFrameSource(cameraID, mjpegURL string) *FrameSource {
	return &FrameSource{
		cameraID: cameraID,
		url:      mjpegURL,
		cancel:   make(chan struct{}),
	}
}

func (fs *FrameSource) Start() error {
	fs.mu.Lock()
	if fs.running {
		fs.mu.Unlock()
		return nil
	}
	fs.running = true
	fs.mu.Unlock()

	go fs.loop()
	return nil
}

func (fs *FrameSource) Stop() {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.running {
		close(fs.cancel)
		fs.running = false
	}
}

func (fs *FrameSource) loop() {
	for {
		select {
		case <-fs.cancel:
			return
		default:
		}

		resp, err := http.Get(fs.url)
		if err != nil {
			// Retry after a short delay
			select {
			case <-fs.cancel:
				return
			case <-time.After(time.Second):
			}
			continue
		}

		boundary := extractBoundary(resp.Header.Get("Content-Type"))
		if boundary == "" {
			resp.Body.Close()
			return
		}

		reader := bufio.NewReader(resp.Body)

		for {
			select {
			case <-fs.cancel:
				resp.Body.Close()
				return
			default:
			}

			frame, err := readJPEGFrame(reader, boundary)
			if err != nil {
				break
			}
			ws.SendFrame(fs.cameraID, frame)
		}
		resp.Body.Close()
	}
}

func extractBoundary(contentType string) string {
	for _, part := range bytes.Split([]byte(contentType), []byte(";")) {
		part = bytes.TrimSpace(part)
		if bytes.HasPrefix(part, []byte("boundary=")) {
			b := bytes.TrimPrefix(part, []byte("boundary="))
			return "--" + string(b)
		}
	}
	return ""
}

func readJPEGFrame(reader *bufio.Reader, boundary string) ([]byte, error) {
	// Read until boundary line
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return nil, err
		}
		if bytes.Contains(line, []byte(boundary)) {
			break
		}
	}
	// Skip headers until empty line
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return nil, err
		}
		if bytes.Equal(bytes.TrimSpace(line), []byte{}) {
			break
		}
	}
	// Read JPEG data until next boundary
	var buf bytes.Buffer
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		if bytes.Contains(line, []byte(boundary)) {
			break
		}
		buf.Write(line)
	}
	return buf.Bytes(), nil
}
