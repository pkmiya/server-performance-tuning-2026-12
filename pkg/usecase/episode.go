package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/entity"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/errcode"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/external"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/repository"
	"github.com/aws/aws-xray-sdk-go/xray"
	"golang.org/x/sync/errgroup"
)

type ListEpisodesRequest struct {
	Limit    int
	Offset   int
	SeasonID string
	SeriesID string
}

type ListEpisodesResponse struct {
	Episodes entity.Episodes
	Series   entity.SeriesMulti
	Seasons  entity.Seasons
}

func (u *UsecaseImpl) ListEpisodes(ctx context.Context, req *ListEpisodesRequest) (*ListEpisodesResponse, error) {
	ctx, seg := xray.BeginSubsegment(ctx, "usecase.UsecaseImpl#ListEpisodes")
	defer seg.Close(nil)

	key := fmt.Sprintf("%v", req)
	resp := &ListEpisodesResponse{}
	hit, err := u.valkey.Get(ctx, key, resp)
	if err != nil {
		return nil, errcode.New(err)
	}
	if hit {
		return resp, nil
	}

	params := &repository.ListEpisodesParams{
		Limit:    req.Limit,
		Offset:   req.Offset,
		SeasonID: req.SeasonID,
	}
	episodes, err := u.db.Episode.List(ctx, params)
	if err != nil {
		return nil, errcode.New(err)
	}

	seriesIDs := make([]string, 0, len(episodes))
	seasonIDs := make([]string, 0, len(episodes))
	for _, e := range episodes {
		seriesIDs = append(seriesIDs, e.SeriesID)
		if e.SeasonID != nil {
			seasonIDs = append(seasonIDs, *e.SeasonID)
		}
	}
	series, err := u.db.Series.BatchGet(ctx, seriesIDs)
	if err != nil {
		return nil, errcode.New(err)
	}
	seasons, err := u.db.Season.BatchGet(ctx, seasonIDs)
	if err != nil {
		return nil, errcode.New(err)
	}

	episodeIDs := episodes.IDs()
	var ads []external.Ad
	var views []external.View
	var recs []external.Recommendation
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		ads, err = u.external.ListAds(gctx, episodeIDs)
		return err
	})
	g.Go(func() (err error) {
		views, err = u.external.ListViews(gctx, episodeIDs)
		return err
	})
	g.Go(func() (err error) {
		recs, err = u.external.ListRecommendations(gctx, episodeIDs)
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, errcode.New(err)
	}
	external.MergeIntoEpisodes(episodes, ads, views, recs)

	go func() {
		_ = u.external.SendViewEvents(context.WithoutCancel(ctx), episodeIDs)
	}()

	resp = &ListEpisodesResponse{
		Episodes: episodes,
		Series:   series,
		Seasons:  seasons,
	}
	sanitizeListEpisodes(resp)
	u.valkey.Set(ctx, key, resp, time.Second*10)
	return resp, nil
}
