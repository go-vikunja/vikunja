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

package trello

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/richtext"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/utils"

	"github.com/adlio/trello"
)

// Migration represents the trello migration struct
type Migration struct {
	Token string `json:"code"`
	State string `json:"state"`
}

func (m *Migration) OAuthState() string {
	return m.State
}

var trelloColorMap map[string]string

func init() {
	trelloColorMap = make(map[string]string, 30)
	trelloColorMap = map[string]string{
		"green":        "4bce97",
		"yellow":       "f5cd47",
		"orange":       "fea362",
		"red":          "f87168",
		"purple":       "9f8fef",
		"blue":         "579dff",
		"sky":          "6cc3e0",
		"lime":         "94c748",
		"pink":         "e774bb",
		"black":        "8590a2",
		"green_dark":   "1f845a",
		"yellow_dark":  "946f00",
		"orange_dark":  "c25100",
		"red_dark":     "c9372c",
		"purple_dark":  "6e5dc6",
		"blue_dark":    "0c66e4",
		"sky_dark":     "227d9b",
		"lime_dark":    "5b7f24",
		"pink_dark":    "ae4787",
		"black_dark":   "626f86",
		"green_light":  "baf3db",
		"yellow_light": "f8e6a0",
		"orange_light": "fedec8",
		"red_light":    "ffd5d2",
		"purple_light": "dfd8fd",
		"blue_light":   "cce0ff",
		"sky_light":    "c6edfb",
		"lime_light":   "d3f1a7",
		"ping_light":   "fdd0ec",
		"black_light":  "dcdfe4",
		"transparent":  "", // Empty
	}
}

// Name is used to get the name of the trello migration - we're using the docs here to annotate the status route.
// @Summary Get migration status
// @Description Returns if the current user already did the migation or not. This is useful to show a confirmation message in the frontend if the user is trying to do the same migration again.
// @tags migration
// @Produce json
// @Security JWTKeyAuth
// @Success 200 {object} migration.Status "The migration status"
// @Failure 500 {object} models.Message "Internal server error"
// @Router /migration/trello/status [get]
func (m *Migration) Name() string {
	return "trello"
}

// AuthURL returns the url users need to authenticate against
// @Summary Get the auth url from trello
// @Description Returns the auth url where the user needs to get its auth code. This code can then be used to migrate everything from trello to Vikunja.
// @tags migration
// @Produce json
// @Security JWTKeyAuth
// @Success 200 {object} handler.AuthURL "The auth url."
// @Failure 500 {object} models.Message "Internal server error"
// @Router /migration/trello/auth [get]
func (m *Migration) AuthURL(state string) string {
	// The implicit flow returns no state parameter, so it rides in return_url's query.
	returnURL := config.MigrationTrelloRedirectURL.GetString()
	sep := "?"
	if strings.Contains(returnURL, "?") {
		sep = "&"
	}
	return "https://trello.com/1/authorize" +
		"?expiration=never" +
		"&scope=read" +
		"&callback_method=fragment" +
		"&response_type=token" +
		"&name=Vikunja%20Migration" +
		"&key=" + config.MigrationTrelloKey.GetString() +
		"&return_url=" + url.QueryEscape(returnURL+sep+"state="+url.QueryEscape(state))
}

// downloadAttachment hands the oauth token only to the url trello returned, not to wherever it redirects.
func downloadAttachment(spool *migration.SpooledFiles, url, token, name, mime string) (*models.TaskAttachment, error) {
	hc := utils.NewSSRFSafeHTTPClient()
	hc.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("%w: too many redirects", migration.ErrRedirectRefused)
		}
		req.Header.Del("Authorization")
		return nil
	}
	headers := http.Header{
		"Authorization": {`OAuth oauth_consumer_key="` + config.MigrationTrelloKey.GetString() + `", oauth_token="` + token + `"`},
	}
	return spool.DownloadAttachment(hc, url, headers, name, mime)
}

// The SDK hides response headers and drops errors from GetAttachments.
func trelloGet(client *trello.Client, path string, args trello.Arguments, out any) error {
	query := args.ToURLValues()
	query.Set("key", client.Key)
	query.Set("token", client.Token)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, client.BaseURL+"/"+path, nil)
	if err != nil {
		return err
	}
	req.URL.RawQuery = query.Encode()
	reader := migration.JSONReader{Do: func(req *http.Request) (*http.Response, error) {
		client.Throttle()
		return client.Client.Do(req) //nolint:gosec // Uses the SSRF-safe transport.
	}}
	return reader.FetchReadOnly(req, "trello "+path, migration.DecodeResponse(out))
}

var errCardPagination = errors.New("trello card pagination did not advance")

func getBoardCards(client *trello.Client, boardID string) ([]*trello.Card, error) {
	args := trello.Arguments{"fields": "all"}
	var cards []*trello.Card
	for {
		var page []*trello.Card
		if err := trelloGet(client, "boards/"+boardID+"/cards", args, &page); err != nil {
			return nil, err
		}
		if len(page) == 0 {
			return cards, nil
		}
		var oldest string
		for _, card := range page {
			if card == nil || card.ID == "" {
				return nil, errCardPagination
			}
			if oldest == "" || card.ID < oldest {
				oldest = card.ID
			}
		}
		if before := args["before"]; before != "" && oldest >= before {
			return nil, errCardPagination
		}
		args["before"] = oldest
		cards = append(cards, page...)
	}
}

func getTrelloBoards(client *trello.Client) (trelloData []*trello.Board, err error) {
	log.Debugf("[Trello Migration] Getting boards...")

	err = trelloGet(client, "members/me/boards", nil, &trelloData)
	if err != nil {
		return nil, err
	}

	log.Debugf("[Trello Migration] Got %d trello boards", len(trelloData))

	return
}

func getTrelloOrganizationsWithBoards(boards []*trello.Board) (boardsByOrg map[string][]*trello.Board) {

	boardsByOrg = make(map[string][]*trello.Board)

	for _, board := range boards {
		// Trello boards without an organization are considered personal boards
		if board.IDOrganization == "" {
			board.IDOrganization = "Personal"
		}

		_, has := boardsByOrg[board.IDOrganization]
		if !has {
			boardsByOrg[board.IDOrganization] = []*trello.Board{}
		}

		boardsByOrg[board.IDOrganization] = append(boardsByOrg[board.IDOrganization], board)
	}

	return
}

func fillCardData(client *trello.Client, board *trello.Board) (err error) {
	allArg := trello.Arguments{"fields": "all"}

	log.Debugf("[Trello Migration] Getting projects for board %s", board.ID)

	err = trelloGet(client, "boards/"+board.ID+"/lists", nil, &board.Lists)
	if err != nil {
		return err
	}

	log.Debugf("[Trello Migration] Got %d projects for board %s", len(board.Lists), board.ID)

	listMap := make(map[string]*trello.List, len(board.Lists))
	for _, list := range board.Lists {
		listMap[list.ID] = list
	}

	log.Debugf("[Trello Migration] Getting cards for board %s", board.ID)

	cards, err := getBoardCards(client, board.ID)
	if err != nil {
		return
	}

	log.Debugf("[Trello Migration] Got %d cards for board %s", len(cards), board.ID)

	for _, card := range cards {
		list, exists := listMap[card.IDList]
		if !exists {
			continue
		}

		if card.Badges.Attachments > 0 {
			err = trelloGet(client, "cards/"+card.ID+"/attachments", allArg, &card.Attachments)
			if err != nil {
				return
			}
		}

		if card.Badges.Comments > 0 {
			err = trelloGet(client, "cards/"+card.ID+"/actions", trello.Arguments{"filter": "commentCard"}, &card.Actions)
			if err != nil {
				return
			}
		}

		if len(card.IDCheckLists) > 0 {
			for _, checkListID := range card.IDCheckLists {
				checklist := &trello.Checklist{}
				err = trelloGet(client, "checklists/"+checkListID, allArg, checklist)
				if err != nil {
					return err
				}

				checklist.CheckItems = []trello.CheckItem{}
				err = trelloGet(client, "checklists/"+checkListID+"/checkItems", allArg, &checklist.CheckItems)
				if err != nil {
					return err
				}

				card.Checklists = append(card.Checklists, checklist)
				log.Debugf("Retrieved checklist %s for card %s", checkListID, card.ID)
			}
		}

		list.Cards = append(list.Cards, card)
	}

	log.Debugf("[Trello Migration] Looked for attachments on all cards of board %s", board.ID)

	return
}

// Converts all previously obtained data from trello into the vikunja format.
// `trelloData` should contain all boards with their projects and cards respectively.
func convertTrelloDataToVikunja(organizationName string, trelloData []*trello.Board, client *trello.Client, currentMember *trello.Member, spool *migration.SpooledFiles) (fullVikunjaHierachie []*models.ProjectWithTasksAndBuckets, err error) {

	log.Debugf("[Trello Migration] ")

	var pseudoParentID int64 = 1
	fullVikunjaHierachie = []*models.ProjectWithTasksAndBuckets{
		{
			Project: models.Project{
				ID:    pseudoParentID,
				Title: organizationName,
			},
		},
	}

	var bucketID int64 = 1

	log.Debugf("[Trello Migration] Converting %d boards to vikunja projects", len(trelloData))

	actionMemberCache := make(map[string]*trello.Member)
	coverClient := utils.NewSSRFSafeHTTPClient()

	for index, board := range trelloData {
		project := &models.ProjectWithTasksAndBuckets{
			Project: models.Project{
				ID:              int64(index+1) + pseudoParentID,
				ParentProjectID: &pseudoParentID,
				Title:           board.Name,
				Description:     board.Desc,
				IsArchived:      board.Closed,
			},
		}

		// Background
		// We're pretty much abusing the backgroundinformation field here - not sure if this is really better than adding a new property to the project
		if board.Prefs.BackgroundImage != "" {
			log.Debugf("[Trello Migration] Downloading background %s for board %s", board.Prefs.BackgroundImage, board.ID)
			buf, err := migration.DownloadFile(board.Prefs.BackgroundImage)
			switch {
			case files.IsErrFileIsTooLarge(err):
				log.Warningf("[Trello Migration] Background of board %s is too large, skipping it", board.ID)
			case err != nil:
				return nil, err
			default:
				log.Debugf("[Trello Migration] Downloaded background %s for board %s", board.Prefs.BackgroundImage, board.ID)
				project.BackgroundInformation = buf
			}
		} else {
			log.Debugf("[Trello Migration] Board %s does not have a background image, not copying...", board.ID)
		}

		for _, l := range board.Lists {
			bucket := &models.Bucket{
				ID:    bucketID,
				Title: l.Name,
			}

			log.Debugf("[Trello Migration] Converting %d cards to tasks from board %s", len(l.Cards), board.ID)

			for _, card := range l.Cards {

				log.Debugf("[Trello Migration] Converting card %s", card.ID)

				// The usual stuff: Title, description, position, bucket id
				task := &models.TaskWithComments{
					Task: models.Task{
						Title:    card.Name,
						BucketID: bucketID,
					},
				}

				task.Description, err = richtext.MarkdownToHTML(card.Desc)
				if err != nil {
					return nil, err
				}

				if card.Due != nil {
					task.DueDate = *card.Due
				}

				// Checklists (as markdown in description)
				for _, checklist := range card.Checklists {
					task.Description += "\n\n<h2> " + html.EscapeString(checklist.Name) + "</h2>\n\n" + `<ul data-type="taskList">`

					for _, item := range checklist.CheckItems {
						task.Description += "\n"
						if item.State == "complete" {
							task.Description += `<li data-checked="true" data-type="taskItem"><label><input type="checkbox" checked="checked"><span></span></label><div><p>` + html.EscapeString(item.Name) + `</p></div></li>`
						} else {
							task.Description += `<li data-checked="false" data-type="taskItem"><label><input type="checkbox"><span></span></label><div><p>` + html.EscapeString(item.Name) + `</p></div></li>`
						}
					}
					task.Description += "</ul>"
				}
				if len(card.Checklists) > 0 {
					log.Debugf("[Trello Migration] Converted %d checklists from card %s", len(card.Checklists), card.ID)
				}

				// Labels
				for _, label := range card.Labels {
					color, exists := trelloColorMap[label.Color]
					if !exists {
						log.Debugf("[Trello Migration] Color %s not mapped for trello card %s, falling back to transparent", label.Color, card.ID)
						color = trelloColorMap["transparent"]
					}

					task.Labels = append(task.Labels, &models.Label{
						Title:    label.Name,
						HexColor: color,
					})

					log.Debugf("[Trello Migration] Converted label %s from card %s", label.ID, card.ID)
				}

				// Attachments
				if len(card.Attachments) > 0 {
					log.Debugf("[Trello Migration] Downloading %d card attachments from card %s", len(card.Attachments), card.ID)
				}
				for _, attachment := range card.Attachments {
					if attachment.IsUpload {
						// Download file and add it as attachment
						log.Debugf("[Trello Migration] Downloading card attachment %s", attachment.ID)

						vikunjaAttachment, err := downloadAttachment(spool, attachment.URL, client.Token, attachment.Name, attachment.MimeType)
						if files.IsErrFileIsTooLarge(err) {
							log.Warningf("[Trello Migration] Card attachment %s is too large, skipping it", attachment.ID)
							continue
						}
						if err != nil {
							return nil, err
						}

						if card.IDAttachmentCover != "" && card.IDAttachmentCover == attachment.ID && vikunjaAttachment.File.Size > 0 {
							vikunjaAttachment.ID = 42
							task.CoverImageAttachmentID = 42
						}

						task.Attachments = append(task.Attachments, vikunjaAttachment)

						log.Debugf("[Trello Migration] Downloaded card attachment %s", attachment.ID)
						continue
					}

					// Other links are not attachments in Vikunja, but we can add them to the description
					task.Description += `<p><a href="` + html.EscapeString(attachment.URL) + `">` + html.EscapeString(attachment.Name) + "</a></p>\n"
				}

				// When the cover image was set manually, we need to add it as an attachment
				if card.ManualCoverAttachment && len(card.Cover.Scaled) > 0 {

					cover := card.Cover.Scaled[len(card.Cover.Scaled)-1]

					// Seems to always return jpg
					coverAttachment, err := spool.DownloadAttachment(coverClient, cover.URL, nil, cover.ID+".jpg", "image/jpg")
					switch {
					case files.IsErrFileIsTooLarge(err):
						log.Warningf("[Trello Migration] Cover of card %s is too large, skipping it", card.ID)
					case err != nil:
						return nil, err
					case coverAttachment.File.Size > 0:
						coverAttachment.ID = 43
						task.Attachments = append(task.Attachments, coverAttachment)
						task.CoverImageAttachmentID = coverAttachment.ID
					}
				}

				for _, action := range card.Actions {
					if action.DidCommentCard() {
						if task.Comments == nil {
							task.Comments = []*models.TaskComment{}
						}

						comment := &models.TaskComment{
							Comment: action.Data.Text,
							Created: action.Date,
							Updated: action.Date,
						}

						if currentMember == nil || action.IDMemberCreator != currentMember.ID {
							if action.MemberCreator == nil {
								if cached, ok := actionMemberCache[action.IDMemberCreator]; ok {
									action.MemberCreator = cached
								} else {
									var member *trello.Member
									err := trelloGet(client, "members/"+action.IDMemberCreator, nil, &member)
									if err != nil {
										log.Errorf("[Trello Migration] Could not get member %s for card %s", action.IDMemberCreator, card.ID)
									}
									actionMemberCache[action.IDMemberCreator] = member
									action.MemberCreator = member
								}
							}

							fullName := action.IDMemberCreator
							if action.MemberCreator != nil {
								fullName = action.MemberCreator.FullName
							}

							//action.MemberCreator.FullName
							comment.Comment = "*" + fullName + "*:\n\n" + comment.Comment
						}

						comment.Comment, err = richtext.MarkdownToHTML(comment.Comment)
						if err != nil {
							return
						}

						task.Comments = append(task.Comments, comment)
					}
				}

				project.Tasks = append(project.Tasks, task)
			}

			project.Buckets = append(project.Buckets, bucket)
			bucketID++
		}

		log.Debugf("[Trello Migration] Converted all cards to tasks for board %s", board.ID)

		fullVikunjaHierachie = append(fullVikunjaHierachie, project)
	}

	return
}

// Migrate gets all tasks from trello for a user and puts them into vikunja
// @Summary Migrate all projects, tasks etc. from trello
// @Description Migrates all projects, tasks, notes, reminders, subtasks and files from trello to vikunja.
// @tags migration
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param migrationCode body trello.Migration true "The auth token previously obtained from the auth url. See the docs for /migration/trello/auth."
// @Success 200 {object} models.Message "A message telling you everything was migrated successfully."
// @Failure 500 {object} models.Message "Internal server error"
// @Router /migration/trello/migrate [post]
func (m *Migration) Migrate(u *user.User) (err error) {
	log.Debugf("[Trello Migration] Starting migration for user %d", u.ID)
	log.Debugf("[Trello Migration] Getting all trello data for user %d", u.ID)

	client := trello.NewClient(config.MigrationTrelloKey.GetString(), m.Token)
	client.Client = utils.NewSSRFSafeHTTPClient()

	boards, err := getTrelloBoards(client)
	if err != nil {
		return
	}

	log.Debugf("[Trello Migration] Got all trello data for user %d", u.ID)

	spool, err := migration.NewSpooledFiles(u)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := spool.Close(); cerr != nil {
			log.Errorf("[Trello Migration] Could not remove downloaded attachments: %s", cerr)
		}
	}()

	organizationMap := getTrelloOrganizationsWithBoards(boards)
	for organizationID, boards := range organizationMap {
		log.Debugf("[Trello Migration] Getting organization with id %s for user %d", organizationID, u.ID)
		orgName := organizationID
		if organizationID != "Personal" {
			organization := &trello.Organization{}
			err := trelloGet(client, "organizations/"+organizationID, nil, organization)
			if err != nil {
				return err
			}
			orgName = organization.DisplayName
		}

		for _, board := range boards {
			log.Debugf("[Trello Migration] Getting card data for board %s for user %d for organization %s", board.ID, u.ID, organizationID)

			err = fillCardData(client, board)
			if err != nil {
				return err
			}

			log.Debugf("[Trello Migration] Got card data for board %s for user %d for organization %s", board.ID, u.ID, organizationID)
		}

		log.Debugf("[Trello Migration] Start converting trello data for user %d for organization %s", u.ID, organizationID)

		currentMember := &trello.Member{}
		err = trelloGet(client, "members/me", nil, currentMember)
		if err != nil {
			return err
		}
		hierarchy, err := convertTrelloDataToVikunja(orgName, boards, client, currentMember, spool)
		if err != nil {
			return err
		}

		log.Debugf("[Trello Migration] Done migrating trello data for user %d for organization %s", u.ID, organizationID)
		log.Debugf("[Trello Migration] Start inserting trello data for user %d for organization %s", u.ID, organizationID)

		err = migration.InsertFromStructureWithFileProvider(hierarchy, u, spool)
		if err != nil {
			return err
		}

		log.Debugf("[Trello Migration] Done inserting trello data for user %d for organization %s", u.ID, organizationID)
	}

	log.Debugf("[Trello Migration] Done migrating all trello data for user %d", u.ID)

	return
}
