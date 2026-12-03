package devtools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxGitHubReleaseBody = 2 << 20

// resolveGitHubLatestTag resolves the latest release tag via the web /releases/latest
// redirect so it does not consume unauthenticated GitHub REST API rate limits.
func resolveGitHubLatestTag(ctx context.Context, client *http.Client, latestURL string, timeout time.Duration) (string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	noRedirect := *client
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	req, err := http.NewRequestWithContext(reqCtx, http.MethodHead, latestURL, nil)
	if err != nil {
		return "", err
	}
	response, err := noRedirect.Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	if response.StatusCode < 300 || response.StatusCode >= 400 {
		return "", fmt.Errorf("GitHub 返回 HTTP %d", response.StatusCode)
	}
	location := response.Header.Get("Location")
	if location == "" {
		return "", errors.New("GitHub 未返回最新版本跳转地址")
	}
	parsed, err := url.Parse(location)
	if err != nil {
		return "", fmt.Errorf("无效的版本跳转地址：%w", err)
	}
	_, tag, found := strings.Cut(parsed.Path, "/releases/tag/")
	tag = strings.TrimSpace(tag)
	if !found || tag == "" || strings.Contains(tag, "/") || strings.Contains(tag, "..") {
		return "", errors.New("无法从 GitHub 跳转地址解析版本号")
	}
	return tag, nil
}

func fetchGitHubLatestRelease(ctx context.Context, client *http.Client, apiURL string, timeout time.Duration, dest any) error {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, apiURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub 返回 HTTP %d", response.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(response.Body, maxGitHubReleaseBody)).Decode(dest)
}
