package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
)

func SendTelegramMessage(text string) {

	url := fmt.Sprintf(
		"https://api.telegram.org/bot%s/sendMessage",
		os.Getenv("TELEGRAM_BOT_TOKEN"),
	)

	chatIDStr := os.Getenv("TELEGRAM_CHAT_ID")
	chatID, err := strconv.ParseInt(chatIDStr, 10, 64)

	message := struct {
		ChatID int64  `json:"chat_id"`
		Text   string `json:"text"`
	}{
		ChatID: chatID,
		Text:   text,
	}

	payload, err := json.Marshal(message)
	if err != nil {
		fmt.Println(err)
	}
	response, err := http.Post(url, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		fmt.Println(err)
	}
	defer func(body io.ReadCloser) {
		if err := body.Close(); err != nil {
			fmt.Println(err)
		}
	}(response.Body)
	if response.StatusCode != http.StatusOK {
		fmt.Println(err)
	}

}
