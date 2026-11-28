package app

import (
	"context"

	adapterbrowser "github.com/Soless1/SoundScout/scout/internal/adapter/soundcloud/browser"
	adapterdemo "github.com/Soless1/SoundScout/scout/internal/adapter/soundcloud/demo"
	adapterhttp "github.com/Soless1/SoundScout/scout/internal/adapter/soundcloud/http"
	"github.com/Soless1/SoundScout/scout/internal/config"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
)

type soundCloudClient interface {
	Search(ctx context.Context, tag string, cursor string) (port.SearchPage, error)
	Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error)
}

func newSoundCloudClient(ctx context.Context, cfg *config.Config) (soundCloudClient, context.CancelFunc, error) {
	sourceCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	stopStartup := context.AfterFunc(ctx, cancel)
	defer stopStartup()

	switch cfg.SoundCloud.Mode {
	case config.SourceLive:
		client := adapterhttp.NewClient(adapterhttp.Options{
			AccessToken:  cfg.SoundCloud.AccessToken,
			ClientID:     cfg.SoundCloud.ClientID,
			ClientSecret: cfg.SoundCloud.ClientSecret,
			Timeout:      cfg.SoundCloud.Timeout,
			RPS:          cfg.SoundCloud.RPS,
			Retries:      cfg.SoundCloud.Retries,
		})
		return client, cancel, nil
	case config.SourceBrowser:
		client, err := adapterbrowser.NewClient(sourceCtx, adapterbrowser.Options{
			ExecPath:  cfg.SoundCloud.BrowserPath,
			Timeout:   cfg.SoundCloud.BrowserTimeout,
			RPS:       cfg.SoundCloud.RPS,
			Retries:   cfg.SoundCloud.Retries,
			NoSandbox: cfg.SoundCloud.BrowserNoSandbox,
		})
		if err != nil {
			cancel()
			return nil, nil, err
		}
		return client, func() {
			client.Close()
			cancel()
		}, nil
	default:
		return adapterdemo.NewClient(cfg.SoundCloud.DemoDelay), cancel, nil
	}
}
