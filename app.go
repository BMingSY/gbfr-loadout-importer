package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	appVersion = "v0.1.0"
	repoOwner  = "BMingSY"
	repoName   = "gbfr-loadout-importer"
)

type UpdateAsset struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type UpdateInfo struct {
	CurrentVersion string        `json:"currentVersion"`
	LatestVersion  string        `json:"latestVersion"`
	HasUpdate      bool          `json:"hasUpdate"`
	ReleaseURL     string        `json:"releaseUrl"`
	Body           string        `json:"body"`
	Assets         []UpdateAsset `json:"assets"`
}

type App struct{ ctx context.Context }

func (a *App) CheckUpdate() (UpdateInfo, error) {
	request, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/"+repoOwner+"/"+repoName+"/releases/latest", nil)
	if err != nil {
		return UpdateInfo{}, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", repoName)
	response, err := (&http.Client{Timeout: 15 * time.Second}).Do(request)
	if err != nil {
		return UpdateInfo{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return UpdateInfo{}, fmt.Errorf("GitHub 返回 HTTP %d", response.StatusCode)
	}
	var release struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
		Body    string `json:"body"`
		Assets  []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 2<<20)).Decode(&release); err != nil {
		return UpdateInfo{}, err
	}
	info := UpdateInfo{CurrentVersion: appVersion, LatestVersion: release.TagName, ReleaseURL: release.HTMLURL, Body: release.Body, HasUpdate: normalizeVersion(release.TagName) != normalizeVersion(appVersion)}
	for _, asset := range release.Assets {
		info.Assets = append(info.Assets, UpdateAsset{Name: asset.Name, URL: asset.URL})
	}
	return info, nil
}

func normalizeVersion(value string) string { return strings.TrimPrefix(strings.TrimSpace(value), "v") }

func (a *App) ApplyUpdate(assetURL string) error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("自动更新目前只支持 Windows")
	}
	if strings.TrimSpace(assetURL) == "" {
		return fmt.Errorf("更新地址为空")
	}
	response, err := (&http.Client{Timeout: 2 * time.Minute}).Get(assetURL)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("下载更新失败，HTTP %d", response.StatusCode)
	}
	temp, err := os.CreateTemp("", "gbfr-loadout-importer-*.exe")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	if _, err := io.Copy(temp, response.Body); err != nil {
		temp.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	if err := exec.Command(tempPath, "/SILENT").Start(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	if a.ctx != nil {
		wailsruntime.Quit(a.ctx)
	}
	return nil
}

func (a *App) configPath() string {
	base, _ := os.UserConfigDir()
	return filepath.Join(base, repoName, "config.json")
}
