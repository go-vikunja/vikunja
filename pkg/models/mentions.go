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

package models

import (
	"bytes"
	"cmp"
	"context"
	"strings"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/modules/avatar"
	"code.vikunja.io/api/pkg/user"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"xorm.io/xorm"
)

func FindMentionedUsersInText(s *xorm.Session, text string) (users map[int64]*user.User, err error) {
	usernames := extractMentionedUsernames(text)
	if len(usernames) == 0 {
		return
	}

	return user.GetUsersByUsername(s, usernames, true)
}

// extractMentionedUsernames parses HTML content and extracts usernames from mention spans.
// It looks for <mention-user data-id="username"> elements and returns the usernames.
func extractMentionedUsernames(htmlText string) []string {
	doc, err := html.Parse(strings.NewReader(htmlText))
	if err != nil {
		return nil
	}

	return mentionedUsernames(doc)
}

func isMention(n *html.Node) bool {
	return n.Type == html.ElementNode && n.Data == "mention-user"
}

func mentionedUsernames(roots ...*html.Node) []string {
	usernames := []string{}
	seen := make(map[string]bool) // Deduplicate usernames
	for _, root := range roots {
		for _, n := range dom.AllNodes(root) {
			if !isMention(n) {
				continue
			}

			username := dom.GetAttributeOr(n, "data-id", "")
			if username != "" && !seen[username] {
				usernames = append(usernames, username)
				seen[username] = true
			}
		}
	}
	return usernames
}

// formatMentionsForEmail replaces mention-user tags with user avatars and names for email display.
// It converts <mention-user data-id="username" data-label="Display Name"> tags to
// <strong><img src="data:..."/> Display Name</strong> with a 20x20 avatar image.
// If data-label is missing, it falls back to data-id. Returns the original HTML unchanged on any error.
func formatMentionsForEmail(s *xorm.Session, htmlText string) string {
	if htmlText == "" {
		return htmlText
	}

	// Create a synthetic body node for fragment parsing
	bodyNode := &html.Node{
		Type:     html.ElementNode,
		Data:     "body",
		DataAtom: atom.Body,
	}

	fragments, err := html.ParseFragment(strings.NewReader(htmlText), bodyNode)
	if err != nil {
		log.Debugf("Failed to parse HTML fragment for mention formatting: %v", err)
		return htmlText
	}

	usernames := mentionedUsernames(fragments...)
	if len(usernames) == 0 {
		return htmlText
	}

	avatars := getAvatarsForMentions(s, usernames)
	for _, fragment := range fragments {
		replaceMentions(fragment, avatars)
	}

	// Render each fragment node back to HTML
	var buf bytes.Buffer
	for _, fragment := range fragments {
		err = html.Render(&buf, fragment)
		if err != nil {
			log.Debugf("Failed to render HTML fragment after mention formatting: %v", err)
			return htmlText
		}
	}

	return buf.String()
}

func getAvatarsForMentions(s *xorm.Session, usernames []string) map[string]string {
	users, err := user.GetUsersByUsername(s, usernames, true)
	if err != nil {
		log.Debugf("Failed to fetch users for mention formatting: %v", err)
		return nil
	}

	avatars := make(map[string]string, len(users))
	for _, u := range users {
		dataURI, err := avatar.GetProvider(u).AsDataURI(context.Background(), u, 20)
		if err == nil {
			avatars[u.Username] = dataURI
		}
	}
	return avatars
}

func replaceMentions(n *html.Node, avatars map[string]string) {
	if isMention(n) {
		displayName := mentionDisplayName(n)
		if displayName != "" {
			dom.ReplaceNode(n, mentionForEmail(displayName, avatars[dom.GetAttributeOr(n, "data-id", "")]))
			return
		}
		log.Debugf("Mention node has no data-label, data-id, or text content, skipping")
	}

	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		replaceMentions(child, avatars)
		child = next
	}
}

func mentionDisplayName(mention *html.Node) string {
	displayName := cmp.Or(
		dom.GetAttributeOr(mention, "data-label", ""),
		dom.GetAttributeOr(mention, "data-id", ""),
	)

	// If still empty and has text content (old format), use that
	if displayName == "" && mention.FirstChild != nil && mention.FirstChild.Type == html.TextNode {
		displayName = strings.TrimPrefix(mention.FirstChild.Data, "@")
	}
	return displayName
}

func mentionForEmail(displayName, avatarDataURI string) *html.Node {
	strongNode := &html.Node{
		Type: html.ElementNode,
		Data: "strong",
	}

	text := "@" + displayName
	if avatarDataURI != "" {
		text = displayName
		strongNode.AppendChild(&html.Node{
			Type: html.ElementNode,
			Data: "img",
			Attr: []html.Attribute{
				{Key: "src", Val: avatarDataURI},
				{Key: "width", Val: "20"},
				{Key: "height", Val: "20"},
				{Key: "style", Val: "border-radius: 50%; vertical-align: middle; margin-right: 4px;"},
				{Key: "alt", Val: displayName},
			},
		})
	}
	strongNode.AppendChild(&html.Node{
		Type: html.TextNode,
		Data: text,
	})
	return strongNode
}
