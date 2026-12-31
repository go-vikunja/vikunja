// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package richtext

import (
	"strings"

	"golang.org/x/net/html"
)

// Changed reports whether inbound markdown differs semantically from stored
// rich-text HTML, so callers can skip rewriting unchanged fields (avoids CalDAV
// read-modify-write churning the HTML and bumping Updated). Both sides are
// canonicalized to markdown before comparing: HTML→markdown isn't an identity, so
// an HTML-domain compare would always report "changed". Errs to true.
func Changed(storedHTML, incomingMarkdown string) bool {
	stored, err := HTMLToMarkdown(storedHTML)
	if err != nil {
		return true
	}
	// A verbatim echo of our own export needs no parse, so it passes even over MaxMarkdownBytes.
	if normalizeMarkdown(stored) == normalizeMarkdown(incomingMarkdown) {
		return false
	}

	incoming, err := canonicalMarkdown(incomingMarkdown)
	if err != nil {
		return true
	}

	return normalizeMarkdown(stored) != normalizeMarkdown(incoming)
}

// HTMLIsEmpty reports whether nothing but whitespace is left once all tags are stripped.
// Images and mentions count as content: the editor stores both without inner text.
func HTMLIsEmpty(htmlInput string) bool {
	tokenizer := html.NewTokenizer(strings.NewReader(htmlInput))
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return true
		case html.TextToken:
			if strings.TrimSpace(string(tokenizer.Text())) != "" {
				return false
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			name, _ := tokenizer.TagName()
			if tag := string(name); tag == "img" || tag == "mention-user" {
				return false
			}
		case html.EndTagToken, html.CommentToken, html.DoctypeToken:
		}
	}
}

// canonicalMarkdown round-trips markdown through HTML so it matches the shape
// HTMLToMarkdown yields from stored HTML. No session needed: a <mention-user> tag
// and an inbound "@username" both reduce to "@username".
func canonicalMarkdown(md string) (string, error) {
	h, err := MarkdownToHTMLWithMentions(nil, nil, nil, md)
	if err != nil {
		return "", err
	}
	return HTMLToMarkdown(h)
}

func normalizeMarkdown(md string) string {
	md = strings.ReplaceAll(md, "\r\n", "\n")
	md = strings.ReplaceAll(md, "\r", "\n")
	return strings.TrimSpace(md)
}
