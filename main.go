package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type WikiResponse struct {
	Holidays []WikiItem `json:"holidays"`
	Events   []WikiItem `json:"events"`
	Births   []WikiItem `json:"births"`
}

type WikiItem struct {
	Text string `json:"text"`
	Year int    `json:"year"`
}

var monthsGenitive = [...]string{
	"", "января", "февраля", "марта", "апреля", "мая", "июня",
	"июля", "августа", "сентября", "октября", "ноября", "декабря",
}

var scienceKeywords = []string{
	"нобел", "изобр", "патент", "открыл", "открыт", "учён", "учен",
	"физик", "химик", "математ", "астроном", "биолог", "инженер",
	"космос", "спутник", "компьютер", "интернет", "лазер", "радио",
	"телескоп", "двигател", "эксперимент", "теори",
}

func main() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")
	if token == "" || chatID == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID must be set")
	}

	// Берём дату по Москве (UTC+3)
	msk := time.FixedZone("MSK", 3*3600)
	now := time.Now().In(msk)

	data, err := fetchWikiDay(now.Month(), now.Day())
	if err != nil {
		log.Fatalf("fetch wiki failed: %v", err)
	}

	msg := buildMessage(now, data)
	if err := sendTelegram(token, chatID, msg); err != nil {
		log.Fatalf("send telegram failed: %v", err)
	}
	log.Println("Morning digest sent successfully!")
}

func fetchWikiDay(month time.Month, day int) (*WikiResponse, error) {
	url := fmt.Sprintf("https://api.wikimedia.org/feed/v1/wikipedia/ru/onthisday/all/%02d/%02d", month, day)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	// Wikimedia API требует понятный User-Agent, иначе может вернуть 403
	req.Header.Set("User-Agent", "BangersSocialCrewBot/1.0 (https://github.com/)")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var result WikiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func matchesScience(text string) bool {
	lower := strings.ToLower(text)
	for _, kw := range scienceKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func pickScienceFacts(events, births []WikiItem, limit int) []string {
	var facts []string

	for _, e := range events {
		if matchesScience(e.Text) {
			facts = append(facts, fmt.Sprintf("• <b>%d</b> — %s", e.Year, html.EscapeString(e.Text)))
			if len(facts) >= limit {
				return facts
			}
		}
	}

	for _, b := range births {
		if matchesScience(b.Text) {
			facts = append(facts, fmt.Sprintf("• <b>%d</b> — родился(ась) %s", b.Year, html.EscapeString(b.Text)))
			if len(facts) >= limit {
				return facts
			}
		}
	}

	// Фолбэк: если за день не нашлось науки/Нобелевки, добираем просто яркими событиями дня
	for _, e := range events {
		line := fmt.Sprintf("• <b>%d</b> — %s", e.Year, html.EscapeString(e.Text))
		facts = append(facts, line)
		if len(facts) >= limit {
			break
		}
	}
	return facts
}

func buildMessage(now time.Time, data *WikiResponse) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "☀️ <b>Доброе утро, Bangers! Сегодня %d %s</b>\n\n", now.Day(), monthsGenitive[now.Month()])

	// Блок праздников (максимум 3)
	sb.WriteString("🎉 <b>Что отмечаем:</b>\n")
	hCount := 0
	for _, h := range data.Holidays {
		if strings.TrimSpace(h.Text) == "" {
			continue
		}
		fmt.Fprintf(&sb, "• %s\n", html.EscapeString(h.Text))
		hCount++
		if hCount >= 3 {
			break
		}
	}
	if hCount == 0 {
		sb.WriteString("• Официальных праздников нет — отличный повод придумать свой!\n")
	}

	// Блок изобретений, открытий и лауреатов (максимум 3)
	facts := pickScienceFacts(data.Events, data.Births, 3)
	if len(facts) > 0 {
		sb.WriteString("\n💡 <b>Открытия, изобретения и люди этого дня:</b>\n")
		for _, f := range facts {
			sb.WriteString(f + "\n")
		}
	}

	return sb.String()
}

func sendTelegram(token, chatID, text string) error {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	payload := map[string]any{
		"chat_id":                  chatID,
		"text":                     text,
		"parse_mode":               "HTML",
		"disable_web_page_preview": true,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := http.Post(apiURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram error %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}
