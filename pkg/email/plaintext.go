package email

import (
	"io"
	"mime/quotedprintable"
	"strings"

	"golang.org/x/net/html"
)

var blockTags = map[string]bool{
	"br": true, "p": true, "div": true, "tr": true, "td": true,
	"li": true, "ul": true, "ol": true, "table": true, "h1": true,
	"h2": true, "h3": true, "h4": true,
}

var skipTags = map[string]bool{
	"script": true, "style": true, "head": true, "title": true,
}

func PlainText(body string) string {
	return collapse(stripHTML(DecodeQuotedPrintable(body)))
}

func DecodeQuotedPrintable(body string) string {
	if !strings.Contains(body, "=3D") && !strings.Contains(body, "=\r\n") && !strings.Contains(body, "=\n") {
		return body
	}
	decoded, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(body)))
	if err != nil || len(decoded) == 0 {
		return body
	}
	return string(decoded)
}

func stripHTML(body string) string {
	if !strings.Contains(body, "<") {
		return body
	}

	var out strings.Builder
	var skipDepth int
	tokenizer := html.NewTokenizer(strings.NewReader(body))

	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return out.String()
		case html.StartTagToken:
			name, _ := tokenizer.TagName()
			tag := string(name)
			if skipTags[tag] {
				skipDepth++
			}
			if blockTags[tag] {
				out.WriteByte(' ')
			}
		case html.EndTagToken:
			name, _ := tokenizer.TagName()
			tag := string(name)
			if skipTags[tag] && skipDepth > 0 {
				skipDepth--
			}
			if blockTags[tag] {
				out.WriteByte(' ')
			}
		case html.SelfClosingTagToken:
			name, _ := tokenizer.TagName()
			if blockTags[string(name)] {
				out.WriteByte(' ')
			}
		case html.TextToken:
			if skipDepth == 0 {
				out.Write(tokenizer.Text())
			}
		}
	}
}

func collapse(text string) string {
	text = strings.ReplaceAll(text, " ", " ")
	return strings.Join(strings.Fields(text), " ")
}
