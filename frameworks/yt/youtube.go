package yt

import (
	"context"
	"log"
	"time"
	"youtube-notifications/config"

	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

const snippet = "snippet"
const date = "date"
const video = "video"
const maxResults = 5

func CallYouTubeApi(query string, channelId string) (*youtube.SearchListResponse, error) {
	ctx := context.Background()

	service, err := youtube.NewService(ctx, option.WithAPIKey(config.MustGet("YOUTUBE_NOTIFICATIONS_YOUTUBE_API_KEY")))

	if err != nil {
		log.Fatalf("Error creating new YouTube client: %v", err)
	}

	pastMonth := time.Now().AddDate(0, 0, -30)
	dateString := pastMonth.Format(time.RFC3339)

	call := service.Search.List([]string{snippet}).
		Q(query).
		PublishedAfter(dateString).
		ChannelId(channelId).
		Order(date).
		Type(video).
		MaxResults(maxResults)

	response, err := call.Do()

	if err != nil {
		return nil, err
	}

	return response, nil
}
