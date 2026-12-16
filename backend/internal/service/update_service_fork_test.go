//go:build unit

package service

// SEERCAT-CUSTOM(fork-update): protect the release source and revision ordering.

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type forkReleaseClient struct {
	updateServiceGitHubClientStub
	latestRepo, rollbackRepo, download string
}

func (c *forkReleaseClient) FetchLatestRelease(_ context.Context, repo string) (*GitHubRelease, error) {
	c.latestRepo = repo
	return c.release, nil
}

func (c *forkReleaseClient) FetchRecentReleases(_ context.Context, repo string, _ int) ([]*GitHubRelease, error) {
	c.rollbackRepo = repo
	return c.recentReleases, nil
}

func (c *forkReleaseClient) DownloadFile(_ context.Context, url, _ string, _ int64) error {
	c.download = url
	return errors.New("stop before installation")
}

func TestUpdateServiceForkRevisions(t *testing.T) {
	versions := []string{"0.2.29", "0.2.29-seerCat.1", "v0.2.29-seerCat.2", "0.2.29-seerCat.10", "v0.2.30-seerCat.1"}
	for i, a := range versions {
		require.Zero(t, compareVersions(a, a))
		for _, b := range versions[i+1:] {
			require.Negative(t, compareVersions(a, b))
			require.Positive(t, compareVersions(b, a))
		}
	}
	require.Zero(t, compareVersions("0.2.29-rc.1", "v0.2.29"))
	client := &forkReleaseClient{}
	for _, v := range versions {
		client.recentReleases = append(client.recentReleases, &GitHubRelease{TagName: v})
	}
	svc := NewUpdateService(&updateServiceCacheStub{}, client, "0.2.30-seerCat.1", "release")
	rollbacks, err := svc.ListRollbackVersions(t.Context())
	require.NoError(t, err)
	require.Equal(t, "gokele/sub2api", client.rollbackRepo)
	require.Equal(t, []RollbackVersion{
		{Version: "0.2.29-seerCat.10"}, {Version: "0.2.29-seerCat.2"}, {Version: "0.2.29-seerCat.1"},
	}, rollbacks)
}

func TestUpdateServiceForkReleaseSource(t *testing.T) {
	const version = "0.2.29-seerCat.2"
	const repo = "https://github.com/gokele/sub2api/releases/"
	const downloads = repo + "download/v" + version + "/"
	archive := fmt.Sprintf("sub2api_%s_%s_%s.tar.gz", version, runtime.GOOS, runtime.GOARCH)
	asset := GitHubAsset{Name: archive, BrowserDownloadURL: downloads + archive}
	checksum := GitHubAsset{Name: "checksums.txt", BrowserDownloadURL: downloads + "checksums.txt"}
	client := &forkReleaseClient{}
	client.release = &GitHubRelease{
		TagName: "v" + version, HTMLURL: repo + "tag/v" + version,
		Assets: []GitHubAsset{asset, checksum, {Name: archive + ".sig", BrowserDownloadURL: downloads + archive + ".sig"}},
	}
	client.recentReleases = []*GitHubRelease{client.release}
	cache := &updateServiceCacheStub{}
	svc := NewUpdateService(cache, client, "0.2.29-seerCat.1", "release")
	err := svc.PerformUpdate(t.Context())
	require.ErrorContains(t, err, "stop before installation")
	require.Equal(t, "gokele/sub2api", client.latestRepo)
	require.Equal(t, downloads+archive, client.download)

	cached, err := svc.getFromCache(t.Context())
	require.NoError(t, err)
	require.True(t, cached.HasUpdate)
	cache.data = strings.ReplaceAll(cache.data, "gokele/sub2api", "Wei-Shaw/sub2api")
	_, err = svc.getFromCache(t.Context())
	require.Error(t, err)

	client.download = ""
	rollbackSvc := NewUpdateService(cache, client, "0.2.29-seerCat.10", "release")
	err = rollbackSvc.RollbackToVersion(t.Context(), "v"+version)
	require.ErrorContains(t, err, "stop before installation")
	require.Equal(t, downloads+archive, client.download)

	for name, assets := range map[string][]GitHubAsset{
		"missing checksum":        {asset},
		"only a sidecar":          {{Name: archive + ".sig", BrowserDownloadURL: downloads + archive + ".sig"}, checksum},
		"foreign archive":         {{Name: archive, BrowserDownloadURL: strings.Replace(asset.BrowserDownloadURL, "gokele", "Wei-Shaw", 1)}, checksum},
		"mismatched checksum tag": {asset, {Name: checksum.Name, BrowserDownloadURL: strings.Replace(checksum.BrowserDownloadURL, version, "0.2.28", 1)}},
		"insecure scheme":         {{Name: archive, BrowserDownloadURL: strings.Replace(asset.BrowserDownloadURL, "https:", "http:", 1)}, checksum},
	} {
		t.Run(name, func(t *testing.T) {
			client.download = ""
			client.release.Assets = assets
			require.Error(t, svc.PerformUpdate(t.Context()))
			require.Error(t, rollbackSvc.RollbackToVersion(t.Context(), version))
			require.Empty(t, client.download)
		})
	}
}
