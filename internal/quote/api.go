package quote

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	Api = "https://bot.lyo.su/quote/generate"
)

type User struct {
	Id            int64       `json:"id"`
	FirstName     string      `json:"first_name,omitempty"`
	LastName      string      `json:"last_name,omitempty"`
	Name          string      `json:"name,omitempty"`
	Username      string      `json:"username,omitempty"`
	Photo         *Photo      `json:"photo,omitempty"`
	EmojiStatusId interface{} `json:"emoji_status,omitempty"`
}

type Photo struct {
	URL       string `json:"url,omitempty"`
	BigFileId string `json:"big_file_id,omitempty"`
}

type Message struct {
	From         User          `json:"from"`
	Text         string        `json:"text,omitempty"`
	Entities     []Entity      `json:"entities,omitempty"`
	Avatar       bool          `json:"avatar,omitempty"`
	ReplyMessage *ReplyMessage `json:"replyMessage,omitempty"`
	Media        interface{}   `json:"media,omitempty"` // Can be Media or []Media
	MediaType    string        `json:"mediaType,omitempty"`
	MediaCrop    bool          `json:"mediaCrop,omitempty"`
}

type Media struct {
	URL        string `json:"url,omitempty"`
	FileId     string `json:"file_id,omitempty"`
	Width      int32  `json:"width,omitempty"`
	Height     int32  `json:"height,omitempty"`
	IsAnimated bool   `json:"is_animated,omitempty"`
}

type Entity struct {
	Type          string `json:"type"`
	Offset        int32  `json:"offset"`
	Length        int32  `json:"length"`
	URL           string `json:"url,omitempty"`
	CustomEmojiId string `json:"custom_emoji_id,omitempty"`
}

type ReplyMessage struct {
	Name     string   `json:"name"`
	Text     string   `json:"text"`
	Entities []Entity `json:"entities,omitempty"`
	ChatId   int64    `json:"chatId,omitempty"`
}

type Request struct {
	BotToken        string    `json:"botToken,omitempty"`
	BackgroundColor string    `json:"backgroundColor,omitempty"`
	Type            string    `json:"type,omitempty"`
	Format          string    `json:"format,omitempty"`
	Width           int       `json:"width,omitempty"`
	Height          int       `json:"height,omitempty"`
	Scale           float64   `json:"scale,omitempty"`
	EmojiBrand      string    `json:"emojiBrand,omitempty"`
	Messages        []Message `json:"messages"`
}

type Response struct {
	Image  string `json:"image"`
	Type   string `json:"type"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Ext    string `json:"ext"`
	Error  string `json:"error,omitempty"`
}

func GenerateQuote(req *Request) (*Response, error) {
	if req.Scale == 0 {
		req.Scale = 2.0
	}
	if req.Type == "" {
		req.Type = "quote"
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	url := Api
	if req.Format != "" {
		url = fmt.Sprintf("%s.%s", Api, req.Format)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var quoteResp Response
	if strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(respData, &quoteResp); err == nil && quoteResp.Image != "" {
			if quoteResp.Type == "" {
				quoteResp.Type = req.Type
			}
			return &quoteResp, nil
		}
	}

	ext := "png"
	if strings.Contains(resp.Header.Get("Content-Type"), "image/webp") {
		ext = "webp"
	}

	return &Response{
		Image: base64.StdEncoding.EncodeToString(respData),
		Type:  req.Type,
		Ext:   ext,
	}, nil
}

func (r *Response) DecodeImage() ([]byte, error) {
	if r.Image == "" {
		return nil, fmt.Errorf("image string is empty")
	}
	return base64.StdEncoding.DecodeString(r.Image)
}
