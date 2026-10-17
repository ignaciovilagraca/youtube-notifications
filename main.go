package main

import (
	"log"
	"strings"
	"youtube-notifications/config"
	"youtube-notifications/database"
	"youtube-notifications/usecases"
)

// The searches come from YOUTUBE_NOTIFICATIONS_SEARCHES (see .env.example):
// "channelID=query;channelID=query". An empty query takes every new video of the channel.
func main() {
	database.InitDatabase()

	for _, search := range strings.Split(config.MustGet("YOUTUBE_NOTIFICATIONS_SEARCHES"), ";") {
		channelID, query, found := strings.Cut(strings.TrimSpace(search), "=")
		if !found || channelID == "" {
			log.Printf("skipping malformed search %q (expected channelID=query)", search)
			continue
		}
		usecases.SearchVideos(strings.TrimSpace(query), strings.TrimSpace(channelID))
	}
}
