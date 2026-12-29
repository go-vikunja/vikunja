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

package wekan

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/richtext"
	"code.vikunja.io/api/pkg/user"
)

// wekanBoard represents the top-level WeKan board JSON export.
type wekanBoard struct {
	ID     string       `json:"_id"`
	Title  string       `json:"title"`
	Labels []wekanLabel `json:"labels"`
	Lists  []wekanList  `json:"lists"`
	Cards  []wekanCard  `json:"cards"`
	// These are flat arrays at root level in the export, linked by IDs.
	Checklists     []wekanChecklist     `json:"checklists"`
	ChecklistItems []wekanChecklistItem `json:"checklistItems"`
	Comments       []wekanComment       `json:"comments"`
	Attachments    []wekanAttachment    `json:"attachments"`
}

type wekanLabel struct {
	ID    string `json:"_id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type wekanList struct {
	ID       string  `json:"_id"`
	Title    string  `json:"title"`
	Sort     float64 `json:"sort"`
	Archived bool    `json:"archived"`
}

type wekanCard struct {
	ID               string     `json:"_id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	ListID           string     `json:"listId"`
	LabelIDs         []string   `json:"labelIds"`
	Sort             float64    `json:"sort"`
	Archived         bool       `json:"archived"`
	StartAt          *time.Time `json:"startAt"`
	DueAt            *time.Time `json:"dueAt"`
	EndAt            *time.Time `json:"endAt"`
	CreatedAt        *time.Time `json:"createdAt"`
	DateLastActivity *time.Time `json:"dateLastActivity"`
	ParentID         string     `json:"parentId"`
}

type wekanChecklist struct {
	ID     string  `json:"_id"`
	CardID string  `json:"cardId"`
	Title  string  `json:"title"`
	Sort   float64 `json:"sort"`
}

type wekanChecklistItem struct {
	ID          string  `json:"_id"`
	ChecklistID string  `json:"checklistId"`
	CardID      string  `json:"cardId"`
	Title       string  `json:"title"`
	Sort        float64 `json:"sort"`
	IsFinished  bool    `json:"isFinished"`
}

type wekanComment struct {
	ID        string     `json:"_id"`
	Text      string     `json:"text"`
	CreatedAt *time.Time `json:"createdAt"`
	CardID    string     `json:"cardId"`
}

type wekanAttachment struct {
	ID     string `json:"_id"`
	CardID string `json:"cardId"`
	File   string `json:"file"` // base64-encoded file contents
	Name   string `json:"name"`
}

// wekanColorMap maps WeKan label color names to hex values.
// Values sourced from WeKan's client/components/cards/labels.css.
var wekanColorMap = map[string]string{
	"white":         "ffffff",
	"green":         "3cb500",
	"yellow":        "fad900",
	"orange":        "ff9f19",
	"red":           "eb4646",
	"purple":        "a632db",
	"blue":          "0079bf",
	"sky":           "00c2e0",
	"lime":          "51e898",
	"pink":          "ff78cb",
	"black":         "4d4d4d",
	"silver":        "c0c0c0",
	"peachpuff":     "ffdab9",
	"crimson":       "dc143c",
	"plum":          "dda0dd",
	"darkgreen":     "006400",
	"slateblue":     "6a5acd",
	"magenta":       "ff00ff",
	"gold":          "ffd700",
	"navy":          "000080",
	"gray":          "808080",
	"saddlebrown":   "8b4513",
	"paleturquoise": "afeeee",
	"mistyrose":     "ffe4e1",
	"indigo":        "4b0082",
}

type converter struct {
	spool               *migration.SpooledFiles
	labelsByID          map[string]wekanLabel
	itemsByChecklistID  map[string][]wekanChecklistItem
	checklistsByCardID  map[string][]wekanChecklist
	commentsByCardID    map[string][]wekanComment
	attachmentsByCardID map[string][]wekanAttachment
	bucketIDsByListID   map[string]int64
}

func convertWekanToVikunja(board *wekanBoard, spool *migration.SpooledFiles) ([]*models.ProjectWithTasksAndBuckets, error) {
	c := &converter{
		spool:               spool,
		labelsByID:          make(map[string]wekanLabel, len(board.Labels)),
		itemsByChecklistID:  make(map[string][]wekanChecklistItem),
		checklistsByCardID:  make(map[string][]wekanChecklist),
		commentsByCardID:    make(map[string][]wekanComment),
		attachmentsByCardID: make(map[string][]wekanAttachment),
		bucketIDsByListID:   make(map[string]int64),
	}

	for _, l := range board.Labels {
		c.labelsByID[l.ID] = l
	}

	for _, item := range board.ChecklistItems {
		c.itemsByChecklistID[item.ChecklistID] = append(c.itemsByChecklistID[item.ChecklistID], item)
	}
	for _, items := range c.itemsByChecklistID {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Sort < items[j].Sort
		})
	}

	for _, cl := range board.Checklists {
		c.checklistsByCardID[cl.CardID] = append(c.checklistsByCardID[cl.CardID], cl)
	}
	for _, cls := range c.checklistsByCardID {
		sort.Slice(cls, func(i, j int) bool {
			return cls[i].Sort < cls[j].Sort
		})
	}

	for _, comment := range board.Comments {
		c.commentsByCardID[comment.CardID] = append(c.commentsByCardID[comment.CardID], comment)
	}

	for _, a := range board.Attachments {
		c.attachmentsByCardID[a.CardID] = append(c.attachmentsByCardID[a.CardID], a)
	}

	// Create buckets from lists, maintaining sort order
	sortedLists := make([]wekanList, len(board.Lists))
	copy(sortedLists, board.Lists)
	sort.Slice(sortedLists, func(i, j int) bool {
		return sortedLists[i].Sort < sortedLists[j].Sort
	})

	buckets := make([]*models.Bucket, 0, len(sortedLists))
	for i, l := range sortedLists {
		bucketID := int64(i + 1)
		c.bucketIDsByListID[l.ID] = bucketID
		buckets = append(buckets, &models.Bucket{
			ID:    bucketID,
			Title: l.Title,
		})
	}

	// Convert cards to tasks
	tasks := make([]*models.TaskWithComments, 0, len(board.Cards))
	for _, card := range board.Cards {
		task, err := c.convertCard(card)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	title := board.Title
	if title == "" {
		title = "Imported WeKan Board"
	}

	project := &models.ProjectWithTasksAndBuckets{
		Project: models.Project{
			Title: title,
		},
		Tasks:   tasks,
		Buckets: buckets,
	}

	return []*models.ProjectWithTasksAndBuckets{project}, nil
}

func (c *converter) convertCard(card wekanCard) (*models.TaskWithComments, error) {
	task := &models.TaskWithComments{
		Task: models.Task{
			Title:    card.Title,
			Position: card.Sort,
			Done:     card.Archived,
			BucketID: c.bucketIDsByListID[card.ListID],
		},
	}

	if card.Description != "" {
		html, err := richtext.MarkdownToHTML(card.Description)
		if err != nil {
			log.Errorf("[WeKan migration] Error converting description to HTML for card %s: %s", card.ID, err.Error())
			task.Description = card.Description
		} else {
			task.Description = html
		}
	}

	if card.StartAt != nil {
		task.StartDate = *card.StartAt
	}
	if card.DueAt != nil {
		task.DueDate = *card.DueAt
	}

	// Labels
	for _, labelID := range card.LabelIDs {
		label, exists := c.labelsByID[labelID]
		if !exists {
			continue
		}

		title := label.Name
		if title == "" {
			title = label.Color
		}

		hexColor := wekanColorMap[label.Color]

		task.Labels = append(task.Labels, &models.Label{
			Title:    title,
			HexColor: hexColor,
		})
	}

	// Checklists → append to description as HTML task list
	var desc strings.Builder
	desc.WriteString(task.Description)
	for _, cl := range c.checklistsByCardID[card.ID] {
		desc.WriteString(migration.ChecklistHTML(cl.Title, c.itemsByChecklistID[cl.ID], func(item wekanChecklistItem) (string, bool) {
			return item.Title, item.IsFinished
		}))
	}
	task.Description = desc.String()

	// Comments
	for _, comment := range c.commentsByCardID[card.ID] {
		commentText := comment.Text
		commentHTML, err := richtext.MarkdownToHTML(comment.Text)
		if err != nil {
			log.Errorf("[WeKan migration] Error converting comment to HTML for card %s: %s", card.ID, err.Error())
		} else {
			commentText = commentHTML
		}
		tc := &models.TaskComment{
			Comment: commentText,
		}
		if comment.CreatedAt != nil {
			tc.Created = *comment.CreatedAt
			tc.Updated = *comment.CreatedAt
		}
		task.Comments = append(task.Comments, tc)
	}

	// Attachments
	for _, a := range c.attachmentsByCardID[card.ID] {
		attachment, err := c.spool.Spool(base64.NewDecoder(base64.StdEncoding, strings.NewReader(a.File)), a.Name)
		if err != nil {
			if migration.MustAbort(err) {
				return nil, err
			}
			log.Errorf("[WeKan migration] Could not import attachment %s of card %s, skipping: %s", a.ID, card.ID, err)
			continue
		}
		task.Attachments = append(task.Attachments, attachment)
	}

	return task, nil
}

func parseWekanJSON(r io.Reader) (*wekanBoard, error) {
	var board wekanBoard
	decoder := json.NewDecoder(migration.SkipUTF8BOM(r))
	err := decoder.Decode(&board)
	if err != nil {
		return nil, err
	}
	return &board, nil
}

type wekanBoardShape struct {
	Labels         []struct{}       `json:"labels"`
	Lists          []struct{}       `json:"lists"`
	Cards          []wekanCardShape `json:"cards"`
	Checklists     []wekanEntityID  `json:"checklists"`
	ChecklistItems []struct{}       `json:"checklistItems"`
	Comments       []wekanEntityID  `json:"comments"`
	Attachments    []struct{}       `json:"attachments"`
}

type wekanEntityID struct {
	ID string `json:"_id"`
}

type wekanCardShape struct {
	wekanEntityID
	LabelIDs []wekanIgnored `json:"labelIds"`
}

// wekanIgnored accepts any JSON value without allocating, so counting ids stays cheap.
type wekanIgnored struct{}

func (*wekanIgnored) UnmarshalJSON([]byte) error { return nil }

func checkUniqueIDs(kind string, entities []wekanEntityID) error {
	seen := make(map[string]struct{}, len(entities))
	for _, e := range entities {
		if _, exists := seen[e.ID]; exists {
			return &migration.ErrInvalidImportFile{Err: fmt.Errorf("duplicate %s id %q", kind, e.ID)}
		}
		seen[e.ID] = struct{}{}
	}
	return nil
}

// Migrator is the WeKan migration struct.
type Migrator struct{}

// convertWekanToVikunja replays checklists and comments into every card sharing an id.
func (m *Migrator) ValidateFile(file io.ReaderAt, size int64) error {
	var shape wekanBoardShape
	if err := json.NewDecoder(migration.SkipUTF8BOM(io.NewSectionReader(file, 0, size))).Decode(&shape); err != nil {
		return nil //nolint:nilerr // the import job reports parse errors
	}

	count := len(shape.Labels) + len(shape.Lists) + len(shape.Cards) + len(shape.Checklists) +
		len(shape.ChecklistItems) + len(shape.Comments) + len(shape.Attachments)
	cardIDs := make([]wekanEntityID, 0, len(shape.Cards))
	for _, card := range shape.Cards {
		count += len(card.LabelIDs)
		cardIDs = append(cardIDs, card.wekanEntityID)
	}
	if err := migration.CheckItemCount(int64(count)); err != nil {
		return err
	}

	if err := checkUniqueIDs("card", cardIDs); err != nil {
		return err
	}
	if err := checkUniqueIDs("checklist", shape.Checklists); err != nil {
		return err
	}
	return checkUniqueIDs("comment", shape.Comments)
}

// Name is used to identify the wekan migration.
// @Summary Get migration status
// @Description Returns if the current user already did the migration or not. This is useful to show a confirmation message in the frontend if the user is trying to do the same migration again.
// @tags migration
// @Produce json
// @Security JWTKeyAuth
// @Success 200 {object} migration.Status "The migration status"
// @Failure 500 {object} models.Message "Internal server error"
// @Router /migration/wekan/status [get]
func (m *Migrator) Name() string {
	return "wekan"
}

// Migrate takes a WeKan board JSON export and imports it into Vikunja.
// @Summary Import all projects, tasks etc. from a WeKan board export
// @Description Imports all projects, tasks, labels, checklists, comments, and attachments from a WeKan board JSON export into Vikunja.
// @tags migration
// @Accept x-www-form-urlencoded
// @Produce json
// @Security JWTKeyAuth
// @Param import formData string true "The WeKan board JSON export file."
// @Success 200 {object} models.Message "A message telling you everything was migrated successfully."
// @Failure 500 {object} models.Message "Internal server error"
// @Router /migration/wekan/migrate [put]
func (m *Migrator) Migrate(user *user.User, file io.ReaderAt, size int64) error {
	if size == 0 {
		return &migration.ErrFileIsEmpty{}
	}

	if err := m.ValidateFile(file, size); err != nil {
		return err
	}

	board, err := parseWekanJSON(io.NewSectionReader(file, 0, size))
	if err != nil {
		return err
	}

	if board.Title == "" && len(board.Cards) == 0 {
		return &migration.ErrFileIsEmpty{}
	}

	spool, err := migration.NewSpooledFiles(user)
	if err != nil {
		return err
	}
	defer spool.Close()

	vikunjaData, err := convertWekanToVikunja(board, spool)
	if err != nil {
		return err
	}

	return migration.InsertFromStructureWithFileProvider(vikunjaData, user, spool)
}
