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
	"strconv"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func TestKanbanViewBucketFiltering(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	view, err := GetProjectViewByID(s, 4)
	require.NoError(t, err)

	project, err := GetProjectSimpleByID(s, view.ProjectID)
	require.NoError(t, err)

	buckets, err := GetTasksInBucketsForView(s, view, []*Project{project}, &taskSearchOptions{}, &user.User{ID: 1})
	require.NoError(t, err)

	taskBuckets := map[int64][]int64{}
	for _, b := range buckets {
		for _, tsk := range b.Tasks {
			taskBuckets[tsk.ID] = append(taskBuckets[tsk.ID], b.ID)
		}
	}

	for tid, bs := range taskBuckets {
		assert.Lenf(t, bs, 1, "task %d appears in multiple buckets: %v", tid, bs)
	}

	for _, id := range []int64{40, 41, 42, 43, 44, 45, 46} {
		assert.NotContains(t, taskBuckets, id)
	}
}

// TestTaskSearchRelevanceRanking verifies that a multi-word search ranks the task
// matching all words above tasks matching only some. The ranking uses ParadeDB's
// relevance score and is therefore only enforced on ParadeDB; on other databases
// we only assert that the matching tasks are returned (no order guarantee),
// keeping the test green across the whole CI database matrix.
func TestTaskSearchRelevanceRanking(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	allWords := &Task{Title: "Backup server migration", ProjectID: 1}
	require.NoError(t, allWords.Create(s, usr))
	oneWordA := &Task{Title: "Backup of old files", ProjectID: 1}
	require.NoError(t, oneWordA.Create(s, usr))
	oneWordB := &Task{Title: "server room booking", ProjectID: 1}
	require.NoError(t, oneWordB.Create(s, usr))
	// Created last on purpose: it has the highest id, so the default id-asc order
	// would place it after the one-word matches. It ranking above them can only
	// come from relevance scoring, not from the fallback ordering.
	lateAllWords := &Task{Title: "server backup checklist", ProjectID: 1}
	require.NoError(t, lateAllWords.Create(s, usr))

	assertRelevanceRanked := func(t *testing.T, tc *TaskCollection) {
		pos := searchTaskPositions(t, s, usr, tc, "backup server")

		require.Contains(t, pos, allWords.ID, "the task matching all words should be returned")

		if db.ParadeDBAvailable() {
			// Compare only the tasks created by this test so fixture tasks (present
			// or future) matching the search cannot break the order assertions.
			for _, id := range []int64{oneWordA.ID, oneWordB.ID, lateAllWords.ID} {
				require.Contains(t, pos, id, "all created tasks should match the search")
			}
			for _, allw := range []int64{allWords.ID, lateAllWords.ID} {
				for _, onew := range []int64{oneWordA.ID, oneWordB.ID} {
					assert.Less(t, pos[allw], pos[onew], "tasks matching all query words should rank above one-word matches by relevance")
				}
			}
		}
	}

	// Without a view: plain "tasks.*, pdb.score(tasks.id)" select.
	t.Run("no view", func(t *testing.T) {
		assertRelevanceRanked(t, &TaskCollection{ProjectID: 1})
	})

	// With a view: exercises the task_positions LEFT JOIN, which adds
	// task_positions.position to the DISTINCT select alongside pdb.score(tasks.id).
	t.Run("list view", func(t *testing.T) {
		assertRelevanceRanked(t, &TaskCollection{ProjectID: 1, ProjectViewID: 1})
	})

	// An explicit sort_by must win over relevance: with `id desc` the lowest-id
	// task (allWords) ranks last, the opposite of what relevance ranking would do.
	// This locks the contract that user-provided sorting disables relevance
	// ranking even on ParadeDB. Only ParadeDB's per-token search matches all
	// three tasks, so the ordering contract is only asserted there (other
	// databases ILIKE the whole phrase and match a different subset).
	t.Run("explicit sort disables relevance ranking", func(t *testing.T) {
		if !db.ParadeDBAvailable() {
			t.Skip("relevance ranking only applies on ParadeDB")
		}

		pos := searchTaskPositions(t, s, usr, &TaskCollection{
			ProjectID: 1,
			SortBy:    []string{"id"},
			OrderBy:   []string{"desc"},
		}, "backup server")

		for _, id := range []int64{allWords.ID, oneWordA.ID, oneWordB.ID} {
			require.Contains(t, pos, id, "all created tasks should match the search")
		}
		assert.Less(t, pos[oneWordB.ID], pos[oneWordA.ID], "tasks must follow the explicit id-desc sort, not relevance")
		assert.Less(t, pos[oneWordA.ID], pos[allWords.ID], "the all-words match (lowest id) ranks last under id-desc, proving relevance was not applied")
	})

	// The all-projects scope appends the Favorites pseudo-project whenever the user
	// has any favorited task (fixtures give user 1 tasks 1 and 15). Both live in
	// projects the user can access, so the favorites arm is redundant, gets dropped
	// and the global search stays relevance-ranked.
	t.Run("global search with in-scope favorites", func(t *testing.T) {
		assertRelevanceRanked(t, &TaskCollection{})
	})

	// Task 13 lives in project 2, which user 1 cannot access: the favorites arm is
	// load-bearing, so the query keeps it and falls back to unranked ordering
	// instead of failing with an unsupported-query-shape error on ParadeDB.
	t.Run("global search with out-of-scope favorite stays unranked", func(t *testing.T) {
		outOfScopeFavorite := &Favorite{EntityID: 13, UserID: usr.ID, Kind: FavoriteKindTask}
		_, err := s.Insert(outOfScopeFavorite)
		require.NoError(t, err)
		defer func() {
			_, err := s.Delete(outOfScopeFavorite)
			require.NoError(t, err)
		}()

		pos := searchTaskPositions(t, s, usr, &TaskCollection{}, "backup server")
		require.Contains(t, pos, allWords.ID)
	})

	// sort_by=done,relevance keeps undone tasks first and ranks by relevance within
	// each group — the quick-actions search shape. On databases that cannot score,
	// the relevance param is dropped and the done,id ordering remains.
	t.Run("explicit done and relevance sort", func(t *testing.T) {
		doneAllWords := &Task{Title: "Backup server runbook", ProjectID: 1, Done: true}
		require.NoError(t, doneAllWords.Create(s, usr))

		pos := searchTaskPositions(t, s, usr, &TaskCollection{
			ProjectID: 1,
			SortBy:    []string{"done", "relevance"},
		}, "backup server")

		require.Contains(t, pos, allWords.ID)
		require.Contains(t, pos, doneAllWords.ID)
		assert.Less(t, pos[allWords.ID], pos[doneAllWords.ID], "undone tasks must come before done tasks")

		if db.ParadeDBAvailable() {
			// doneAllWords matches all query words: only the done sort taking
			// precedence over its high relevance score can place it last.
			for _, undone := range []int64{allWords.ID, oneWordA.ID, oneWordB.ID, lateAllWords.ID} {
				require.Contains(t, pos, undone)
				assert.Less(t, pos[undone], pos[doneAllWords.ID], "undone tasks must come before the done all-words match")
			}
			for _, allw := range []int64{allWords.ID, lateAllWords.ID} {
				for _, onew := range []int64{oneWordA.ID, oneWordB.ID} {
					assert.Less(t, pos[allw], pos[onew], "within the undone group, all-words matches must rank above one-word matches")
				}
			}
		}
	})

	// A numeric search cannot be scored; the relevance param must be dropped
	// instead of producing an unsupported-query-shape error.
	t.Run("relevance sort with numeric search falls back", func(t *testing.T) {
		pos := searchTaskPositions(t, s, usr, &TaskCollection{
			ProjectID: 1,
			SortBy:    []string{"relevance"},
		}, "#1")
		assert.NotEmpty(t, pos)
	})
}

// TestTaskSearchMatching pins ParadeDB's matching contract: per-token matching
// across title and description, word-order independence, and fuzzy matching
// within edit distance 1 against token prefixes (fuzzy(1, t)). Other databases
// fall back to a substring match of the whole search string over each field and
// intentionally match less, so this test is ParadeDB-only.
func TestTaskSearchMatching(t *testing.T) {
	if !db.ParadeDBAvailable() {
		t.Skip("requires ParadeDB")
	}

	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	newTask := func(title, description string) *Task {
		tsk := &Task{Title: title, Description: description, ProjectID: 1}
		require.NoError(t, tsk.Create(s, usr))
		return tsk
	}

	helloWorld := newTask("hello world", "")
	greenOrange := newTask("what is going on with the green orange two", "and some other data")
	orangeTape := newTask("orange twosided tape and so twoish", "sensible data is here to test")
	meeting := newTask("weekly meeting notes", "discuss the quarterly budget forecast")
	ficus := newTask("untitled chore", "watering the ficus plant")
	k8s := newTask("kubernetes cluster maintenance", "")

	created := []*Task{helloWorld, greenOrange, orangeTape, meeting, ficus, k8s}

	tests := []struct {
		name   string
		search string
		want   []*Task
	}{
		{"prefix match", "Hell", []*Task{helloWorld}},
		// helloWorld matches too: fuzzy and prefix compose, "wo" is one edit
		// from "two" and a prefix of "world".
		{"prefix match across tasks", "two", []*Task{greenOrange, orangeTape, helloWorld}},
		{"all words in one field", "Hello World", []*Task{helloWorld}},
		{"typo one edit away", "Hello orld", []*Task{helloWorld}},
		{"typo in one of two words", "kubernets cluster", []*Task{k8s}},
		{"description-only match", "data", []*Task{greenOrange, orangeTape}},
		{"description-only single task", "ficus", []*Task{ficus}},
		{"terms split between title and description", "meeting budget", []*Task{meeting}},
		{"terms split across tasks' fields", "data orange", []*Task{greenOrange, orangeTape}},
		{"word order reversed", "orange green", []*Task{greenOrange, orangeTape}},
		{"word order as written", "green orange", []*Task{greenOrange, orangeTape}},
		{"no matching token", "xylophone", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, tt.search)

			want := map[int64]bool{}
			for _, tsk := range tt.want {
				want[tsk.ID] = true
			}

			// Only the created tasks are asserted on, fixture matches are ignored.
			for _, tsk := range created {
				if want[tsk.ID] {
					assert.Contains(t, pos, tsk.ID, "search %q should match task %q", tt.search, tsk.Title)
				} else {
					assert.NotContains(t, pos, tsk.ID, "search %q should not match task %q", tt.search, tsk.Title)
				}
			}
		})
	}

	// Regardless of word order, the task matching both words must rank above
	// the task matching only one.
	for _, query := range []string{"green orange", "orange green"} {
		t.Run("ranking "+query, func(t *testing.T) {
			pos := searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, query)
			require.Contains(t, pos, greenOrange.ID)
			require.Contains(t, pos, orangeTape.ID)
			assert.Less(t, pos[greenOrange.ID], pos[orangeTape.ID], "the task matching both words should rank first")
		})
	}
}

// searchTaskPositions runs a search and returns each returned task's position
// in the result order, keyed by task id.
func searchTaskPositions(t *testing.T, s *xorm.Session, usr *user.User, tc *TaskCollection, query string) map[int64]int {
	t.Helper()

	got, _, _, err := tc.ReadAll(s, usr, query, 1, 50)
	require.NoError(t, err)

	gotTasks, is := got.([]*Task)
	require.True(t, is)

	pos := map[int64]int{}
	for i, tsk := range gotTasks {
		pos[tsk.ID] = i
	}
	return pos
}

// TestTaskSearchTitleBoost pins the 1.5x title boost: a title match ranks above
// a description match, but never above a task matching more query words.
func TestTaskSearchTitleBoost(t *testing.T) {
	if !db.ParadeDBAvailable() {
		t.Skip("requires ParadeDB")
	}

	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	titleHit := &Task{Title: "wombat expedition", ProjectID: 1}
	require.NoError(t, titleHit.Create(s, usr))
	descHit := &Task{Title: "some errand", Description: "planning the wombat visit", ProjectID: 1}
	require.NoError(t, descHit.Create(s, usr))
	descBoth := &Task{Title: "chores", Description: "wombat capybara sightings", ProjectID: 1}
	require.NoError(t, descBoth.Create(s, usr))

	t.Run("title match ranks above description match", func(t *testing.T) {
		pos := searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, "wombat")
		require.Contains(t, pos, titleHit.ID)
		require.Contains(t, pos, descHit.ID)
		assert.Less(t, pos[titleHit.ID], pos[descHit.ID], "a boosted title match (1.5) must outrank a description match (1.0)")
	})

	t.Run("more matched words beat the title boost", func(t *testing.T) {
		pos := searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, "wombat capybara")
		require.Contains(t, pos, descBoth.ID)
		require.Contains(t, pos, titleHit.ID)
		assert.Less(t, pos[descBoth.ID], pos[titleHit.ID], "two description matches (2.0) must outrank one boosted title match (1.5)")
	})
}

func TestDBTaskSearcher_NoScopeReturnsNothing(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	total, err := s.Count(&Task{})
	require.NoError(t, err)
	require.Positive(t, total)

	searcher := &dbTaskSearcher{s: s, a: &user.User{ID: 1}}
	tasks, count, err := searcher.Search(&taskSearchOptions{
		page:    1,
		perPage: 50,
		sortby:  []*sortParam{{sortBy: taskPropertyID, orderBy: orderAscending}},
	})
	require.NoError(t, err)
	assert.Empty(t, tasks)
	assert.Zero(t, count)
}

func TestTaskSearchByNumber(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	tsk := &Task{
		Title:     "search me by number",
		ProjectID: 1,
	}
	require.NoError(t, tsk.Create(s, usr))
	require.NotEqual(t, tsk.ID, tsk.Index, "this test needs a task whose id and index differ")

	// The number conditions are OR-ed onto the text search, they never replace it.
	idAsText := strconv.FormatInt(tsk.ID, 10)
	textHit := &Task{
		Title:       "invoice " + idAsText + " needs review",
		Description: "paid " + idAsText,
		ProjectID:   1,
	}
	require.NoError(t, textHit.Create(s, usr))

	search := func(query string) map[int64]int {
		return searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, query)
	}

	t.Run("id", func(t *testing.T) {
		assert.Contains(t, search(strconv.FormatInt(tsk.ID, 10)), tsk.ID)
	})
	t.Run("index", func(t *testing.T) {
		assert.Contains(t, search(strconv.FormatInt(tsk.Index, 10)), tsk.ID)
	})
	t.Run("index with prefix", func(t *testing.T) {
		assert.Contains(t, search("#"+strconv.FormatInt(tsk.Index, 10)), tsk.ID)
	})
	t.Run("id with prefix is an index, not an id", func(t *testing.T) {
		assert.NotContains(t, search("#"+strconv.FormatInt(tsk.ID, 10)), tsk.ID)
	})
	t.Run("number in text does not match a number", func(t *testing.T) {
		assert.NotContains(t, search("nonexistent "+strconv.FormatInt(tsk.ID, 10)), tsk.ID)
	})
	t.Run("tasks with the number in their text still match", func(t *testing.T) {
		found := search(idAsText)
		assert.Contains(t, found, tsk.ID, "the task with that id")
		assert.Contains(t, found, textHit.ID, "the task mentioning that number in its title and description")
	})
	t.Run("index with prefix still matches text", func(t *testing.T) {
		indexHit := &Task{
			Title:     "ticket #" + strconv.FormatInt(tsk.Index, 10) + " follow-up",
			ProjectID: 1,
		}
		require.NoError(t, indexHit.Create(s, usr))

		found := search("#" + strconv.FormatInt(tsk.Index, 10))
		assert.Contains(t, found, tsk.ID, "the task with that index")
		assert.Contains(t, found, indexHit.ID, "the task mentioning that index in its title")
	})
}

// TestTaskSearchShortTokens guards against one- and two-character words turning a
// fuzzy ParadeDB search into "match everything".
func TestTaskSearchShortTokens(t *testing.T) {
	if !db.ParadeDBAvailable() {
		t.Skip("requires ParadeDB") //nolint:forbidigo // fuzzy short-token behaviour is ParadeDB-specific
	}

	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	nope := &Task{Title: "nope list", ProjectID: 1}
	require.NoError(t, nope.Create(s, usr))
	typo := &Task{Title: "nopee list", ProjectID: 1}
	require.NoError(t, typo.Create(s, usr))
	exactShort := &Task{Title: "ticket x 1 follow-up", ProjectID: 1}
	require.NoError(t, exactShort.Create(s, usr))
	unrelated := &Task{Title: "gardening shed", Description: "tools and soil", ProjectID: 1}
	require.NoError(t, unrelated.Create(s, usr))
	prefixHit := &Task{Title: "taxonomy review", ProjectID: 1}
	require.NoError(t, prefixHit.Create(s, usr))
	numberHit := &Task{Title: "123 report", ProjectID: 1}
	require.NoError(t, numberHit.Create(s, usr))

	all := searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, "")

	t.Run("word with a trailing single character", func(t *testing.T) {
		pos := searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, "NOPE-1")
		assert.Contains(t, pos, nope.ID)
		assert.Contains(t, pos, typo.ID, "long words keep their typo tolerance")
		assert.NotContains(t, pos, unrelated.ID)
		assert.Less(t, len(pos), len(all), "the search must not return every task")
	})

	t.Run("only short words", func(t *testing.T) {
		pos := searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, "x 1")
		assert.Contains(t, pos, exactShort.ID)
		assert.NotContains(t, pos, unrelated.ID)
		assert.NotContains(t, pos, nope.ID)
		assert.Less(t, len(pos), len(all), "the search must not return every task")
	})

	t.Run("two characters prefix-match a longer word", func(t *testing.T) {
		pos := searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, "ta")
		assert.Contains(t, pos, prefixHit.ID)
		assert.NotContains(t, pos, unrelated.ID)
		assert.NotContains(t, pos, nope.ID)
		assert.Less(t, len(pos), len(all), "the search must not return every task")
	})

	t.Run("one character prefix-matches without matching unrelated tasks", func(t *testing.T) {
		pos := searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, "1")
		assert.Contains(t, pos, numberHit.ID)
		assert.Contains(t, pos, exactShort.ID)
		assert.NotContains(t, pos, unrelated.ID)
		assert.NotContains(t, pos, nope.ID)
		assert.Less(t, len(pos), len(all), "the search must not return every task")
	})

	t.Run("short words are case-insensitive", func(t *testing.T) {
		pos := searchTaskPositions(t, s, usr, &TaskCollection{ProjectID: 1}, "TA")
		assert.Contains(t, pos, prefixHit.ID)
	})
}

func TestTaskSearchByIdentifierAndURL(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	other := &Project{
		Title:      "other project",
		Identifier: "other",
	}
	require.NoError(t, other.Create(s, usr))
	inOther := &Task{
		Title:     "lives in another project",
		ProjectID: other.ID,
	}
	require.NoError(t, inOther.Create(s, usr))
	inCurrent := &Task{
		Title:     "lives in the current project",
		ProjectID: 1,
	}
	require.NoError(t, inCurrent.Create(s, usr))
	require.NotEqual(t, inCurrent.ID, inCurrent.Index, "this test needs a task whose id and index differ")

	search := func(query string, tc *TaskCollection) map[int64]int {
		return searchTaskPositions(t, s, usr, tc, query)
	}
	ident := "OTHER-" + strconv.FormatInt(inOther.Index, 10)

	t.Run("unknown identifier does not find the task", func(t *testing.T) {
		assert.NotContains(t, search("NOPE-"+strconv.FormatInt(inOther.Index, 10), &TaskCollection{}), inOther.ID)
	})
	t.Run("inaccessible identifier yields no exact condition", func(t *testing.T) {
		// Project 2 (TEST2) is owned by user 3 and not shared with user 1.
		target, err := (&dbTaskSearcher{s: s, a: &user.User{ID: 1}}).searchTarget("TEST2-1")
		require.NoError(t, err)
		assert.Nil(t, target.cond("tasks"))
	})
	t.Run("task url finds the task by id", func(t *testing.T) {
		url := "https://app.vikunja.cloud/tasks/" + strconv.FormatInt(inOther.ID, 10)
		assert.Contains(t, search(url, &TaskCollection{}), inOther.ID)
	})
	t.Run("task ref url finds the task", func(t *testing.T) {
		url := "https://app.vikunja.cloud/tasks/" + strconv.FormatInt(other.ID, 10) + "-" + strconv.FormatInt(inOther.Index, 10)
		assert.Contains(t, search(url, &TaskCollection{}), inOther.ID)
	})
	t.Run("task ref url to an inaccessible project finds nothing", func(t *testing.T) {
		// Task 13 is index 1 in project 2, which is owned by user 3 and not shared with user 1.
		assert.NotContains(t, search("https://app.vikunja.cloud/tasks/2-1", &TaskCollection{}), int64(13))
	})
	t.Run("task url does not match by index", func(t *testing.T) {
		url := "https://app.vikunja.cloud/tasks/" + strconv.FormatInt(inCurrent.Index, 10)
		assert.NotContains(t, search(url, &TaskCollection{}), inCurrent.ID)
	})
	t.Run("exact hit comes first despite an explicit sort", func(t *testing.T) {
		textHit := &Task{
			Title:     "later mention of " + ident,
			ProjectID: 1,
		}
		require.NoError(t, textHit.Create(s, usr))
		require.Greater(t, textHit.ID, inOther.ID)

		found := search(ident, &TaskCollection{
			SortBy:  []string{"id"},
			OrderBy: []string{"desc"},
		})
		require.Contains(t, found, inOther.ID)
		require.Contains(t, found, textHit.ID)
		assert.Less(t, found[inOther.ID], found[textHit.ID])
	})
	t.Run("exact hit comes first with a bucket filter", func(t *testing.T) {
		textHit := &Task{
			Title:     "bucketed mention of " + ident,
			ProjectID: 1,
		}
		require.NoError(t, textHit.Create(s, usr))

		found := search(ident, &TaskCollection{
			Filter:  "bucket_id != 0",
			SortBy:  []string{"id"},
			OrderBy: []string{"desc"},
		})
		require.Contains(t, found, inOther.ID)
		require.Contains(t, found, textHit.ID)
		assert.Less(t, found[inOther.ID], found[textHit.ID])
	})
	t.Run("exact id comes first despite an explicit sort", func(t *testing.T) {
		idText := strconv.FormatInt(inOther.ID, 10)
		textHit := &Task{
			Title:     "invoice " + idText,
			ProjectID: 1,
		}
		require.NoError(t, textHit.Create(s, usr))

		found := search(idText, &TaskCollection{
			SortBy:  []string{"id"},
			OrderBy: []string{"desc"},
		})
		require.Contains(t, found, inOther.ID)
		require.Contains(t, found, textHit.ID)
		assert.Less(t, found[inOther.ID], found[textHit.ID])
	})
}

func TestTaskSearchPreferProject(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	usr := &user.User{ID: 1}

	other := &Project{
		Title: "other project",
	}
	require.NoError(t, other.Create(s, usr))

	// The other project's tasks get the lower ids, so the default id sort lists them first.
	inOther := &Task{
		Title:     "preferable elsewhere",
		ProjectID: other.ID,
	}
	require.NoError(t, inOther.Create(s, usr))
	doneInPreferred := &Task{
		Title:     "preferable finished",
		ProjectID: 1,
		Done:      true,
	}
	require.NoError(t, doneInPreferred.Create(s, usr))
	inPreferred := &Task{
		Title:     "preferable here",
		ProjectID: 1,
	}
	require.NoError(t, inPreferred.Create(s, usr))

	t.Run("without a preferred project the id decides", func(t *testing.T) {
		found := searchTaskPositions(t, s, usr, &TaskCollection{}, "preferable")
		assert.Less(t, found[inOther.ID], found[inPreferred.ID])
	})
	t.Run("the preferred project comes first", func(t *testing.T) {
		found := searchTaskPositions(t, s, usr, &TaskCollection{PreferProjectID: 1}, "preferable")
		assert.Less(t, found[inPreferred.ID], found[inOther.ID])
	})
	t.Run("an explicit sort wins over the preferred project", func(t *testing.T) {
		found := searchTaskPositions(t, s, usr, &TaskCollection{
			PreferProjectID: 1,
			SortBy:          []string{"done"},
		}, "preferable")
		assert.Less(t, found[inPreferred.ID], found[inOther.ID])
		assert.Less(t, found[inOther.ID], found[doneInPreferred.ID])
	})
	t.Run("the preferred project comes first with a bucket filter", func(t *testing.T) {
		found := searchTaskPositions(t, s, usr, &TaskCollection{
			PreferProjectID: 1,
			Filter:          "bucket_id != 0",
		}, "preferable")
		require.Contains(t, found, inPreferred.ID)
		require.Contains(t, found, inOther.ID)
		assert.Less(t, found[inPreferred.ID], found[inOther.ID])
	})
}
