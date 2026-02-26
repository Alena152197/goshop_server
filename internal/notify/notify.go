package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"strings"
	"time"
)

// OrderPayload for new order notification.
type OrderPayload struct {
	OrderID       uint
	TotalAmount   float64
	GuestEmail    string
	GuestPhone    string
	ShippingAddr  string
	ClientComment string
	ItemsSummary  string
	CreatedAt     time.Time
}

// EmailSender sends email (SMTP). If host is empty, Send is no-op.
type EmailSender struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

// Send sends email to addr with subject and body (plain text).
func (e *EmailSender) Send(addr, subject, body string) error {
	if e.Host == "" || addr == "" {
		return nil
	}
	msg := []byte("From: " + e.From + "\r\n" +
		"To: " + addr + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		body)
	addrHost := fmt.Sprintf("%s:%d", e.Host, e.Port)
	var auth smtp.Auth
	if e.User != "" {
		auth = smtp.PlainAuth("", e.User, e.Password, e.Host)
	}
	return smtp.SendMail(addrHost, auth, e.From, []string{addr}, msg)
}

// TelegramSender sends message via Bot API.
type TelegramSender struct {
	BotToken string
	ChatID   string
}

// Send sends text to configured chat.
func (t *TelegramSender) Send(text string) error {
	if t.BotToken == "" || t.ChatID == "" {
		return nil
	}
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.BotToken)
	body, _ := json.Marshal(map[string]string{
		"chat_id": t.ChatID,
		"text":    text,
		"parse_mode": "HTML",
	})
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram api: %d", resp.StatusCode)
	}
	return nil
}

// FormatOrderEmailBody returns plain text body for new order email.
func FormatOrderEmailBody(p OrderPayload) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Новый заказ #%d\n", p.OrderID))
	b.WriteString(fmt.Sprintf("Сумма: %.2f\n", p.TotalAmount))
	b.WriteString(fmt.Sprintf("Email: %s\n", p.GuestEmail))
	b.WriteString(fmt.Sprintf("Телефон: %s\n", p.GuestPhone))
	b.WriteString(fmt.Sprintf("Адрес доставки: %s\n", p.ShippingAddr))
	if p.ClientComment != "" {
		b.WriteString(fmt.Sprintf("Комментарий: %s\n", p.ClientComment))
	}
	b.WriteString(fmt.Sprintf("\nСостав:\n%s\n", p.ItemsSummary))
	b.WriteString(fmt.Sprintf("Дата: %s\n", p.CreatedAt.Format(time.RFC3339)))
	return b.String()
}

// FormatOrderTelegramBody returns short HTML for Telegram.
func FormatOrderTelegramBody(p OrderPayload) string {
	return fmt.Sprintf("🛒 <b>Новый заказ #%d</b>\nСумма: %.2f\nКонтакт: %s / %s\nАдрес: %s\n\n%s",
		p.OrderID, p.TotalAmount, p.GuestEmail, p.GuestPhone, p.ShippingAddr, p.ItemsSummary)
}
