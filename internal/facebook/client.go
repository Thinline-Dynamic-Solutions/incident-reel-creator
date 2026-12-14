// Package facebook posts text, photos, and Reels to a Facebook Page.
// Page ID and token come from the caller. This package does not ship credentials.
package facebook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const defaultVersion = "v21.0"

// Client talks to the Facebook Graph API for a single Page.
type Client struct {
	PageID  string
	Token   string
	BaseURL string
	HTTP    *http.Client
}

// Error is returned when the Graph API rejects a request.
type Error struct {
	Status  int
	Code    int
	Subcode int
	Message string
	Retry   bool
}

func (e *Error) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("facebook %d (code %d/%d): %s", e.Status, e.Code, e.Subcode, e.Message)
	}
	return fmt.Sprintf("facebook %d: %s", e.Status, e.Message)
}

// FromEnv builds a client from FB_PAGE_ID and FB_PAGE_TOKEN.
// FACEBOOK_PAGE_ID and FACEBOOK_PAGE_TOKEN are accepted as aliases.
func FromEnv() (*Client, error) {
	pageID := firstEnv("FB_PAGE_ID", "FACEBOOK_PAGE_ID")
	token := firstEnv("FB_PAGE_TOKEN", "FACEBOOK_PAGE_TOKEN")
	if pageID == "" || token == "" {
		return nil, fmt.Errorf("set FB_PAGE_ID and FB_PAGE_TOKEN (or FACEBOOK_PAGE_ID and FACEBOOK_PAGE_TOKEN)")
	}
	c := &Client{PageID: pageID, Token: token}
	if v := firstEnv("FB_GRAPH_VERSION", "FACEBOOK_GRAPH_VERSION"); v != "" {
		if !strings.HasPrefix(v, "v") {
			v = "v" + v
		}
		c.BaseURL = "https://graph.facebook.com/" + v
	}
	return c, nil
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func (c *Client) base() string {
	if c.BaseURL != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return "https://graph.facebook.com/" + defaultVersion
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 60 * time.Second}
}

// CreatePost publishes a text post on the Page and returns its post ID.
func (c *Client) CreatePost(ctx context.Context, message, link string) (string, error) {
	return c.CreatePostAt(ctx, message, link, time.Time{})
}

// CreatePostAt publishes a feed post. A non-zero when asks Facebook to backdate it.
func (c *Client) CreatePostAt(ctx context.Context, message, link string, when time.Time) (string, error) {
	form := url.Values{
		"message":      {message},
		"access_token": {c.Token},
	}
	if link != "" {
		form.Set("link", link)
	}
	if !when.IsZero() {
		form.Set("backdated_time", strconv.FormatInt(when.Unix(), 10))
		form.Set("backdated_time_granularity", "min")
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := c.do(ctx, http.MethodPost, c.base()+"/"+url.PathEscape(c.PageID)+"/feed", form, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("facebook: empty post id in response")
	}
	return out.ID, nil
}

// CreatePhotoPost publishes one or more images as a Page post and returns the post ID.
func (c *Client) CreatePhotoPost(ctx context.Context, message string, photos [][]byte, names []string) (string, error) {
	return c.CreatePhotoPostAt(ctx, message, photos, names, time.Time{})
}

// CreatePhotoPostAt publishes photos. A non-zero when asks Facebook to backdate the post.
func (c *Client) CreatePhotoPostAt(ctx context.Context, message string, photos [][]byte, names []string, when time.Time) (string, error) {
	if len(photos) == 0 {
		return "", fmt.Errorf("facebook: no photos")
	}
	if len(photos) == 1 {
		return c.publishSinglePhoto(ctx, message, photos[0], photoName(names, 0), when)
	}
	var mediaIDs []string
	for i, p := range photos {
		id, err := c.uploadUnpublishedPhoto(ctx, p, photoName(names, i))
		if err != nil {
			return "", err
		}
		mediaIDs = append(mediaIDs, id)
	}
	form := url.Values{
		"message":      {message},
		"access_token": {c.Token},
	}
	for i, id := range mediaIDs {
		form.Set(fmt.Sprintf("attached_media[%d]", i), fmt.Sprintf(`{"media_fbid":"%s"}`, id))
	}
	if !when.IsZero() {
		form.Set("backdated_time", strconv.FormatInt(when.Unix(), 10))
		form.Set("backdated_time_granularity", "min")
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := c.do(ctx, http.MethodPost, c.base()+"/"+url.PathEscape(c.PageID)+"/feed", form, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("facebook: multi-photo feed returned no id")
	}
	return out.ID, nil
}

func photoName(names []string, i int) string {
	if i < len(names) && strings.TrimSpace(names[i]) != "" {
		return filepath.Base(names[i])
	}
	return fmt.Sprintf("photo-%d.jpg", i)
}

func (c *Client) publishSinglePhoto(ctx context.Context, message string, photo []byte, filename string, when time.Time) (string, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fields := [][2]string{{"message", message}, {"published", "true"}, {"access_token", c.Token}}
	if !when.IsZero() {
		fields = append(fields,
			[2]string{"backdated_time", strconv.FormatInt(when.Unix(), 10)},
			[2]string{"backdated_time_granularity", "min"},
		)
	}
	for _, kv := range fields {
		if err := mw.WriteField(kv[0], kv[1]); err != nil {
			return "", err
		}
	}
	part, err := mw.CreateFormFile("source", filename)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(photo); err != nil {
		return "", err
	}
	if err := mw.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/"+url.PathEscape(c.PageID)+"/photos", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	var out struct {
		PostID string `json:"post_id"`
		ID     string `json:"id"`
	}
	if err := c.send(&http.Client{Timeout: 2 * time.Minute}, req, &out); err != nil {
		return "", err
	}
	postID := out.PostID
	if postID == "" && out.ID != "" {
		postID = c.PageID + "_" + out.ID
	}
	if postID == "" {
		return "", fmt.Errorf("facebook: photo upload returned no post id")
	}
	return postID, nil
}

func (c *Client) uploadUnpublishedPhoto(ctx context.Context, photo []byte, filename string) (string, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for _, kv := range [][2]string{
		{"published", "false"},
		{"temporary", "true"},
		{"access_token", c.Token},
	} {
		if err := mw.WriteField(kv[0], kv[1]); err != nil {
			return "", err
		}
	}
	part, err := mw.CreateFormFile("source", filename)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(photo); err != nil {
		return "", err
	}
	if err := mw.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/"+url.PathEscape(c.PageID)+"/photos", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	var out struct {
		ID string `json:"id"`
	}
	if err := c.send(&http.Client{Timeout: 2 * time.Minute}, req, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("facebook: unpublished photo upload returned no id")
	}
	return out.ID, nil
}

// StartReel opens a Reel upload session and returns the video ID and where to send the file.
func (c *Client) StartReel(ctx context.Context) (videoID, uploadURL string, err error) {
	form := url.Values{"upload_phase": {"start"}, "access_token": {c.Token}}
	var out struct {
		VideoID   string `json:"video_id"`
		UploadURL string `json:"upload_url"`
	}
	if err := c.do(ctx, http.MethodPost, c.base()+"/"+url.PathEscape(c.PageID)+"/video_reels", form, &out); err != nil {
		return "", "", err
	}
	if out.VideoID == "" || out.UploadURL == "" {
		return "", "", fmt.Errorf("facebook: reel start returned no video id or upload url")
	}
	return out.VideoID, out.UploadURL, nil
}

// UploadReel sends the whole video file to the upload URL from StartReel.
func (c *Client) UploadReel(ctx context.Context, uploadURL, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, f)
	if err != nil {
		return err
	}
	req.ContentLength = info.Size()
	req.Header.Set("Authorization", "OAuth "+c.Token)
	req.Header.Set("offset", "0")
	req.Header.Set("file_size", strconv.FormatInt(info.Size(), 10))
	req.Header.Set("Content-Type", "application/octet-stream")
	return c.send(&http.Client{Timeout: 10 * time.Minute}, req, nil)
}

// FinishReel publishes an uploaded Reel on the Page with its description.
func (c *Client) FinishReel(ctx context.Context, videoID, description string) error {
	form := url.Values{
		"upload_phase": {"finish"},
		"video_id":     {videoID},
		"video_state":  {"PUBLISHED"},
		"description":  {description},
		"access_token": {c.Token},
	}
	return c.do(ctx, http.MethodPost, c.base()+"/"+url.PathEscape(c.PageID)+"/video_reels", form, nil)
}

// PostReel uploads an MP4 as a Page Reel and returns the video ID.
func (c *Client) PostReel(ctx context.Context, path, description string) (string, error) {
	videoID, uploadURL, err := c.StartReel(ctx)
	if err != nil {
		return "", err
	}
	if err := c.UploadReel(ctx, uploadURL, path); err != nil {
		return videoID, err
	}
	if err := c.FinishReel(ctx, videoID, description); err != nil {
		return videoID, err
	}
	return videoID, nil
}

// UploadVideo posts a Page video. A non-zero when asks Facebook to backdate it.
// Facebook still shows a vertical video in Reels.
func (c *Client) UploadVideo(ctx context.Context, path, title, description string, when time.Time) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	fields := [][2]string{{"title", title}, {"description", description}, {"access_token", c.Token}}
	if !when.IsZero() {
		backdate, err := json.Marshal(map[string]any{
			"backdated_time": when.Unix(), "backdated_time_granularity": "min", "hide_from_newsfeed": false,
		})
		if err != nil {
			return "", err
		}
		fields = append(fields, [2]string{"backdated_post", string(backdate)})
	}
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		for _, kv := range fields {
			if err := mw.WriteField(kv[0], kv[1]); err != nil {
				pw.CloseWithError(err)
				return
			}
		}
		part, err := mw.CreateFormFile("source", filepath.Base(path))
		if err == nil {
			_, err = io.Copy(part, f)
		}
		if err == nil {
			err = mw.Close()
		}
		pw.CloseWithError(err)
	}()
	endpoint := strings.Replace(c.base(), "://graph.", "://graph-video.", 1) + "/" + url.PathEscape(c.PageID) + "/videos"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, pr)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	var out struct {
		ID string `json:"id"`
	}
	if err := c.send(&http.Client{Timeout: 10 * time.Minute}, req, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("facebook: video upload returned no id")
	}
	return out.ID, nil
}

// VideoStatus is how far Facebook has got with an uploaded video.
type VideoStatus struct {
	State   string // ready, processing, error, ...
	Publish string // published, not_published, ...
	PostID  string // the Page post, as page-id_post-id, once known
	Error   string
}

// Video reports a video's processing and publishing state.
func (c *Client) Video(ctx context.Context, videoID string) (VideoStatus, error) {
	endpoint := c.base() + "/" + url.PathEscape(videoID) + "?fields=status,post_id&access_token=" + url.QueryEscape(c.Token)
	var out struct {
		PostID string `json:"post_id"`
		Status struct {
			VideoStatus string `json:"video_status"`
			Publishing  struct {
				PublishStatus string `json:"publish_status"`
			} `json:"publishing_phase"`
			Processing struct {
				Errors []struct {
					Message string `json:"message"`
				} `json:"errors"`
			} `json:"processing_phase"`
		} `json:"status"`
	}
	if err := c.do(ctx, http.MethodGet, endpoint, nil, &out); err != nil {
		return VideoStatus{}, err
	}
	s := VideoStatus{State: out.Status.VideoStatus, Publish: out.Status.Publishing.PublishStatus}
	if out.PostID != "" {
		s.PostID = c.PageID + "_" + out.PostID
	}
	for _, e := range out.Status.Processing.Errors {
		s.Error = e.Message
	}
	return s, nil
}

// WaitPublished waits until Facebook has processed the video and made its post.
// Reels report a publish status; plain videos only get a post ID.
func (c *Client) WaitPublished(ctx context.Context, videoID string, reel bool) (VideoStatus, error) {
	for {
		st, err := c.Video(ctx, videoID)
		if err != nil {
			return st, err
		}
		if st.State == "error" {
			return st, fmt.Errorf("facebook could not process the video: %s", st.Error)
		}
		if st.PostID != "" && ((reel && st.Publish == "published") || (!reel && st.State == "ready")) {
			return st, nil
		}
		select {
		case <-ctx.Done():
			return st, fmt.Errorf("video %s not published in time (%s, %s)", videoID, st.State, st.Publish)
		case <-time.After(10 * time.Second):
		}
	}
}

func (c *Client) do(ctx context.Context, method, endpoint string, form url.Values, out any) error {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	return c.send(c.httpClient(), req, out)
}

func (c *Client) send(hc *http.Client, req *http.Request, out any) error {
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		var ge struct {
			Error struct {
				Message string `json:"message"`
				Code    int    `json:"code"`
				Subcode int    `json:"error_subcode"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &ge)
		msg := ge.Error.Message
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
		}
		msg = redact(msg, c.Token)
		retry := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 ||
			ge.Error.Code == 4 || ge.Error.Code == 17 || ge.Error.Code == 32
		return &Error{
			Status:  resp.StatusCode,
			Code:    ge.Error.Code,
			Subcode: ge.Error.Subcode,
			Message: msg,
			Retry:   retry,
		}
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("facebook decode: %w", err)
		}
	}
	return nil
}

func redact(s, token string) string {
	if token == "" {
		return s
	}
	return strings.ReplaceAll(s, token, "[token]")
}
