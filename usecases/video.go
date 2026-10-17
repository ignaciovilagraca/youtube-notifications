package usecases

import (
	"strings"
	"time"
	"youtube-notifications/database"
	"youtube-notifications/domain"
	"youtube-notifications/frameworks/telegram"
	"youtube-notifications/frameworks/yt"

	"google.golang.org/api/youtube/v3"
)

func SearchVideos(query, channelId string) {
	response, err := yt.CallYouTubeApi(query, channelId)
	if err != nil {
		return
	}

	lastResult := database.FetchLastVideo(channelId)

	for _, item := range response.Items {
		if isValidVideo(item, query, lastResult) {
			video, err := buildVideoFromResult(item, nil)
			if err != nil {
				return
			}

			err = database.SaveVideo(video)
			if err != nil {
				return
			}

			err = telegram.CallTelegramApi(video)
			if err != nil {
				return
			}
		}
	}
}

func isValidVideo(item *youtube.SearchResult, query string, lastResult *domain.Video) bool {
	itemTitle := strings.ToLower(item.Snippet.Title)
	searchParameters := strings.Fields(query)

	for _, parameter := range searchParameters {
		if !strings.Contains(itemTitle, parameter) {
			return false
		}
	}

	return lastResult == nil || isNewer(item.Snippet.PublishedAt, lastResult.PublishedAt)
}

func buildVideoFromResult(searchResult *youtube.SearchResult, video *domain.Video) (*domain.Video, error) {
	date, err := time.Parse(time.RFC3339, searchResult.Snippet.PublishedAt)

	if err != nil {
		return nil, err
	}

	video = &domain.Video{
		Id:          searchResult.Id.VideoId,
		ChannelId:   searchResult.Snippet.ChannelId,
		Title:       searchResult.Snippet.Title,
		PublishedAt: date,
	}

	return video, nil
}

func isNewer(dateString string, date time.Time) bool {
	var parsedDate, err = time.Parse(time.RFC3339, dateString)

	if err != nil {
		return false
	}

	return parsedDate.After(date)
}
