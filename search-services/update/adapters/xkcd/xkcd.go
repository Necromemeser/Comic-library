package xkcd

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"yadro.com/course/update/core"
)

type Client struct {
	log    *slog.Logger
	client http.Client
	url    string
}

func NewClient(url string, timeout time.Duration, log *slog.Logger) (*Client, error) {
	if url == "" {
		return nil, fmt.Errorf("empty base url specified")
	}
	return &Client{
		client: http.Client{Timeout: timeout},
		log:    log,
		url:    url,
	}, nil
}

type xkcdResponse struct {
	Num        int    `json:"num"`
	Img        string `json:"img"`
	Title      string `json:"title"`
	SafeTitle  string `json:"safe_title"`
	Transcript string `json:"transcript"`
	Alt        string `json:"alt"`
}

func (c Client) Get(ctx context.Context, id int) (core.XKCDInfo, error) {
	url := fmt.Sprintf("%s/%d/info.0.json", c.url, id)
	c.log.Debug("requesting XKCD comic", "url", url, "id", id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		c.log.Error("failed to create request", "error", err, "url", url)
		return core.XKCDInfo{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		c.log.Error("failed to execute request", "error", err, "url", url)
		return core.XKCDInfo{}, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusNotFound {
		c.log.Debug("comic not found (404), skipping", "id", id)
		return core.XKCDInfo{}, core.ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("unexpected status: %d", resp.StatusCode)
		c.log.Error("unexpected response status", "status", resp.StatusCode, "url", url)
		return core.XKCDInfo{}, err
	}

	var data xkcdResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		c.log.Error("failed to decode response", "error", err, "url", url)
		return core.XKCDInfo{}, err
	}

	c.log.Debug("xkcd comic received",
		"id", data.Num,
		"title", data.Title,
	)

	return core.XKCDInfo{
		ID:         data.Num,
		URL:        data.Img,
		Title:      data.Title,
		SafeTitle:  data.SafeTitle,
		Transcript: data.Transcript,
		Alt:        data.Alt,
	}, nil
}

func (c Client) LastID(ctx context.Context) (int, error) {
	url := fmt.Sprintf("%s/info.0.json", c.url)
	c.log.Debug("requesting last XKCD comic", "url", url)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		c.log.Error("failed to create request", "error", err, "url", url)
		return 0, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		c.log.Error("failed to execute request", "error", err, "url", url)
		return 0, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		c.log.Error("unexpected response status", "status", resp.StatusCode, "url", url)
		return 0, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var data xkcdResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		c.log.Error("failed to decode response", "error", err, "url", url)
		return 0, err
	}

	c.log.Debug("last XKCD comic received", "id", data.Num)

	return data.Num, nil
}
