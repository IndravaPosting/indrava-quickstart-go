package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Client is the smallest useful Indrava client: bearer auth, JSON in and out, one retry on 429.
type Client struct {
	BaseURL string // origin, without /api/v1
	Key     string
	HTTP    *http.Client
}

func NewClient() (*Client, error) {
	key := os.Getenv("INDRAVA_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("set INDRAVA_API_KEY (create one in the app under Developers)")
	}
	base := os.Getenv("INDRAVA_BASE_URL")
	if base == "" {
		base = "https://api.indrava.net"
	}
	return &Client{BaseURL: strings.TrimRight(base, "/"), Key: key, HTTP: &http.Client{Timeout: 30 * time.Second}}, nil
}

// APIError carries the status and body of a refusal.
type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string { return fmt.Sprintf("indrava: %d %s", e.Status, e.Body) }

func (c *Client) do(method, url, contentType string, body []byte, out any) error {
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequest(method, url, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.Key)
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		res, err := c.HTTP.Do(req)
		if err != nil {
			return err
		}
		data, _ := io.ReadAll(res.Body)
		res.Body.Close()
		// A 429 was not processed, so repeating even a POST is safe.
		if res.StatusCode == http.StatusTooManyRequests && attempt < 2 {
			wait, _ := strconv.Atoi(res.Header.Get("Retry-After"))
			time.Sleep(time.Duration(min(max(wait, 1), 60)) * time.Second)
			continue
		}
		if res.StatusCode >= 300 {
			return &APIError{res.StatusCode, string(data)}
		}
		if out == nil || len(data) == 0 {
			return nil
		}
		return json.Unmarshal(data, out)
	}
}

// JSON calls an /api/v1 path with an optional JSON body.
func (c *Client) JSON(method, path string, in, out any) error {
	var body []byte
	ct := ""
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
		ct = "application/json"
	}
	return c.do(method, c.BaseURL+"/api/v1"+path, ct, body, out)
}

type Channel struct {
	ID       string `json:"id"`
	Provider string `json:"provider"`
	Name     string `json:"name"`
	Status   string `json:"status"`
}

func (c *Client) Channels() ([]Channel, error) {
	var out []Channel
	return out, c.JSON("GET", "/channels", nil, &out)
}

// Upload adds a file to the media library and returns its id. The route lives outside /api/v1.
func (c *Client) Upload(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, _ := w.CreateFormFile("file", filepath.Base(path))
	part.Write(data)
	w.Close()
	var out struct {
		ID string `json:"id"`
	}
	err = c.do("POST", c.BaseURL+"/media/upload", w.FormDataContentType(), buf.Bytes(), &out)
	return out.ID, err
}

type Part struct {
	Text     string   `json:"text"`
	MediaIDs []string `json:"mediaIds,omitempty"`
}

type Target struct {
	ChannelID string `json:"channelId"`
}

type SavePost struct {
	Action         string   `json:"action"` // draft, schedule or now
	ScheduledAt    string   `json:"scheduledAt,omitempty"`
	Parts          []Part   `json:"parts"`
	Targets        []Target `json:"targets"`
	IdempotencyKey string   `json:"idempotencyKey,omitempty"`
}

func (c *Client) SavePost(p SavePost) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	return out.ID, c.JSON("POST", "/posts", p, &out)
}
