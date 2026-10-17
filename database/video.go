package database

import "youtube-notifications/domain"

func FetchLastVideo(channelId string) *domain.Video {
	var video domain.Video
	row := DB.QueryRow("select id, channel_id, title, publishedAt from video "+
		"where channel_id = ? "+
		"order by publishedAt desc "+
		"limit 1", channelId)

	err := row.Scan(&video.Id, &video.ChannelId, &video.Title, &video.PublishedAt)
	if err != nil {
		return nil
	}

	return &video
}

func SaveVideo(video *domain.Video) error {
	_, err := DB.Exec("insert into video (id, channel_id, title, publishedAt) values (?, ?, ?, ?)", video.Id, video.ChannelId, video.Title, video.PublishedAt)
	return err
}
