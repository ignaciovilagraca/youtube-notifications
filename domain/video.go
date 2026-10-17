package domain

import "time"

type Video struct {
	Id          string
	ChannelId   string
	Title       string
	PublishedAt time.Time
}
