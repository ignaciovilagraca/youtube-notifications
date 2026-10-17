package telegram

import (
	"bytes"
	"fmt"
	"net/http"
	"youtube-notifications/config"
	"youtube-notifications/domain"
)

const telegramApi = "https://api.telegram.org/bot%v/sendMessage"
const youtubeLink = "https://www.youtube.com/watch?v=%v"

func CallTelegramApi(video *domain.Video) error {
	url := fmt.Sprintf(telegramApi, config.MustGet("YOUTUBE_NOTIFICATIONS_TELEGRAM_TOKEN"))
	text := fmt.Sprintf(youtubeLink, video.Id)
	bodyString := fmt.Sprintf(`{"text": "%s", "chat_id": "%v"}`, text, config.MustGet("YOUTUBE_NOTIFICATIONS_TELEGRAM_CHAT_ID"))
	body := []byte(bodyString)
	request, err := http.NewRequest("POST", url, bytes.NewBuffer(body))

	request.Header.Add("Content-Type", "application/json")

	if err != nil {
		return err
	}

	client := &http.Client{}
	res, err := client.Do(request)
	if err != nil {
		return err
	}

	defer res.Body.Close()

	return nil
}
