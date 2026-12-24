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
	"context"
	"slices"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

const (
	moveView          = int64(4)
	moveDefaultBucket = int64(1)
	moveDoneBucket    = int64(3)
	yearInSeconds     = int64(365 * 24 * 60 * 60)
)

// moveBoard adds three buckets to view 4 of project 1:
// target 27@100 29@250 30@700, source 9@130 10@310 11@900, other 12@55 31@420.
// Every other card of the view gets a position far below them.
type moveBoard struct {
	target, source, other int64
}

func newMoveBoard(t *testing.T, s *xorm.Session) *moveBoard {
	t.Helper()

	seated := []*TaskBucket{}
	require.NoError(t, s.Where("project_view_id = ?", moveView).OrderBy("task_id").Find(&seated))
	for i, tb := range seated {
		setMovePosition(t, s, tb.TaskID, float64(10000+137*i))
	}

	b := &moveBoard{
		target: addMoveBucket(t, s, moveView, "target"),
		source: addMoveBucket(t, s, moveView, "source"),
		other:  addMoveBucket(t, s, moveView, "other"),
	}
	seatMoveTask(t, s, 27, b.target, 100)
	seatMoveTask(t, s, 29, b.target, 250)
	seatMoveTask(t, s, 30, b.target, 700)
	seatMoveTask(t, s, 9, b.source, 130)
	seatMoveTask(t, s, 10, b.source, 310)
	seatMoveTask(t, s, 11, b.source, 900)
	seatMoveTask(t, s, 12, b.other, 55)
	seatMoveTask(t, s, 31, b.other, 420)
	return b
}

func addMoveBucket(t *testing.T, s *xorm.Session, viewID int64, title string) int64 {
	t.Helper()
	b := &Bucket{
		Title:         title,
		ProjectViewID: viewID,
		CreatedByID:   1,
		Position:      100,
	}
	_, err := s.Insert(b)
	require.NoError(t, err)
	return b.ID
}

func setMoveLimit(t *testing.T, s *xorm.Session, bucketID, limit int64) {
	t.Helper()
	_, err := s.ID(bucketID).Cols("limit").Update(&Bucket{Limit: limit})
	require.NoError(t, err)
}

func setMovePosition(t *testing.T, s *xorm.Session, taskID int64, position float64) {
	t.Helper()
	require.NoError(t, upsertTaskPosition(s, &TaskPosition{
		TaskID:        taskID,
		ProjectViewID: moveView,
		Position:      position,
	}))
}

func seatMoveTask(t *testing.T, s *xorm.Session, taskID, bucketID int64, position float64) {
	t.Helper()
	require.NoError(t, (&TaskBucket{
		TaskID:        taskID,
		ProjectViewID: moveView,
		BucketID:      bucketID,
	}).upsert(s))
	setMovePosition(t, s, taskID, position)
}

func updateMoveTask(t *testing.T, s *xorm.Session, taskID int64, task *Task, cols ...string) {
	t.Helper()
	_, err := s.ID(taskID).Cols(cols...).NoAutoTime().Update(task)
	require.NoError(t, err)
}

func updateMoveView(t *testing.T, s *xorm.Session, view *ProjectView, cols ...string) {
	t.Helper()
	_, err := s.ID(moveView).Cols(cols...).Update(view)
	require.NoError(t, err)
}

func addSecondBoard(t *testing.T, s *xorm.Session) *ProjectView {
	t.Helper()
	view := &ProjectView{
		ProjectID:               1,
		Title:                   "Second board",
		ViewKind:                ProjectViewKindKanban,
		BucketConfigurationMode: BucketConfigurationModeManual,
	}
	require.NoError(t, view.Create(s, &user.User{ID: 1}))
	require.NotZero(t, view.DoneBucketID)
	return view
}

func newBucketMove(ids []int64, bucketID, after int64) *BulkTaskUpdate {
	return &BulkTaskUpdate{
		BulkTask: BulkTask{TaskIDs: ids},
		BucketMove: &BulkTaskBucketMove{
			BucketID:    bucketID,
			AfterTaskID: after,
		},
	}
}

// runBulkMove reports a refused permission check as ErrGenericForbidden, like the web handler.
func runBulkMove(s *xorm.Session, a web.Auth, bt *BulkTaskUpdate) error {
	can, err := bt.CanUpdate(s, a)
	if err != nil {
		return err
	}
	if !can {
		return ErrGenericForbidden{}
	}
	return bt.Update(s, a)
}

func mustBulkMove(t *testing.T, s *xorm.Session, ids []int64, bucketID, after int64) *BulkTaskUpdate {
	t.Helper()
	bt := newBucketMove(ids, bucketID, after)
	require.NoError(t, runBulkMove(s, &user.User{ID: 1}, bt))
	return bt
}

func moveBucketOrder(t *testing.T, s *xorm.Session, viewID, bucketID int64) (order []int64, positions []float64) {
	t.Helper()
	rows := []*TaskPosition{}
	require.NoError(t, s.
		Table("task_buckets").
		Select("task_buckets.task_id, task_positions.position").
		Join("INNER", "task_positions", "task_positions.task_id = task_buckets.task_id AND task_positions.project_view_id = task_buckets.project_view_id").
		Where("task_buckets.project_view_id = ? AND task_buckets.bucket_id = ?", viewID, bucketID).
		OrderBy("task_positions.position ASC, task_buckets.task_id ASC").
		Find(&rows))
	for _, r := range rows {
		order = append(order, r.TaskID)
		positions = append(positions, r.Position)
	}
	return order, positions
}

func assertMoveOrder(t *testing.T, s *xorm.Session, bucketID int64, want ...int64) {
	t.Helper()
	order, positions := moveBucketOrder(t, s, moveView, bucketID)
	assert.Equal(t, want, order)
	last := 0.0
	for i, p := range positions {
		assert.GreaterOrEqual(t, p-last, MinPositionSpacing*0.999, "task %d is too close to its predecessor", order[i])
		last = p
	}
}

func assertUniqueViewPositions(t *testing.T, s *xorm.Session) {
	t.Helper()
	rows := []*TaskPosition{}
	require.NoError(t, s.Where("project_view_id = ?", moveView).Find(&rows))
	seen := make(map[float64]int64, len(rows))
	for _, r := range rows {
		other, dup := seen[r.Position]
		assert.False(t, dup, "tasks %d and %d share position %f", other, r.TaskID, r.Position)
		seen[r.Position] = r.TaskID
	}
}

func moveBucketOf(t *testing.T, s *xorm.Session, taskID, viewID int64) int64 {
	t.Helper()
	tb := &TaskBucket{}
	has, err := s.Where("task_id = ? AND project_view_id = ?", taskID, viewID).Get(tb)
	require.NoError(t, err)
	require.True(t, has, "task %d has no bucket in view %d", taskID, viewID)
	return tb.BucketID
}

func storedMoveTask(t *testing.T, s *xorm.Session, taskID int64) *Task {
	t.Helper()
	task := &Task{}
	has, err := s.ID(taskID).Get(task)
	require.NoError(t, err)
	require.True(t, has)
	return task
}

type moveTaskState struct {
	Done            bool
	HasDoneAt       bool
	Due, Start, End int64
	Description     string
	// Buckets by view title, both by title because ids differ between fixture loads.
	Buckets   map[string]string
	Reminders []string
}

func moveUnix(d time.Time) int64 {
	if d.IsZero() {
		return 0
	}
	return d.Unix()
}

// moveOutcome is everything a move may change besides positions, for every task of project 1.
func moveOutcome(t *testing.T, s *xorm.Session) map[int64]moveTaskState {
	t.Helper()

	tasks := []*Task{}
	require.NoError(t, s.Where("project_id = ?", 1).Find(&tasks))
	out := make(map[int64]moveTaskState, len(tasks))
	for _, task := range tasks {
		st := moveTaskState{
			Done:        task.Done,
			HasDoneAt:   !task.DoneAt.IsZero(),
			Due:         moveUnix(task.DueDate),
			Start:       moveUnix(task.StartDate),
			End:         moveUnix(task.EndDate),
			Description: task.Description,
			Buckets:     map[string]string{},
		}

		placed := []*TaskBucket{}
		require.NoError(t, s.Where("task_id = ?", task.ID).Find(&placed))
		for _, tb := range placed {
			view, err := GetProjectViewByID(s, tb.ProjectViewID)
			require.NoError(t, err)
			bucket, err := getBucketByID(s, tb.BucketID)
			require.NoError(t, err)
			st.Buckets[view.Title] = bucket.Title
		}

		reminders := []*TaskReminder{}
		require.NoError(t, s.Where("task_id = ?", task.ID).Find(&reminders))
		for _, r := range reminders {
			st.Reminders = append(st.Reminders, r.Reminder.UTC().Format(time.RFC3339)+" "+string(r.RelativeTo)+" "+(time.Duration(r.RelativePeriod)*time.Second).String())
		}
		slices.Sort(st.Reminders)
		out[task.ID] = st
	}
	return out
}

type moveSnapshot struct {
	Outcome   map[int64]moveTaskState
	Positions map[int64]float64
}

func takeMoveSnapshot(t *testing.T, s *xorm.Session) moveSnapshot {
	t.Helper()
	rows := []*TaskPosition{}
	require.NoError(t, s.Where("project_view_id = ?", moveView).Find(&rows))
	positions := make(map[int64]float64, len(rows))
	for _, r := range rows {
		positions[r.TaskID] = r.Position
	}
	return moveSnapshot{
		Outcome:   moveOutcome(t, s),
		Positions: positions,
	}
}

func dispatchedMoveTaskIDs(s *xorm.Session) (ids []int64) {
	events.DispatchPending(context.Background(), s)
	for _, e := range events.GetDispatchedEvents((&TaskUpdatedEvent{}).Name()) {
		ids = append(ids, e.(*TaskUpdatedEvent).Task.ID)
	}
	slices.Sort(ids)
	return ids
}

func TestBulkTask_BucketMove_Order(t *testing.T) {
	type orderCase struct {
		name     string
		ids      []int64
		after    int64
		target   []int64
		source   []int64
		other    []int64
		wantFrom map[int64]float64 // exact positions, only where the plan fixes them
	}
	for _, tc := range []orderCase{
		{
			name:   "at the top",
			ids:    []int64{11, 9},
			target: []int64{11, 9, 27, 29, 30},
			source: []int64{10},
			other:  []int64{12, 31},
		},
		{
			name:     "after a card in the middle, spaced evenly",
			ids:      []int64{11, 9},
			after:    29,
			target:   []int64{27, 29, 11, 9, 30},
			source:   []int64{10},
			other:    []int64{12, 31},
			wantFrom: map[int64]float64{11: 400, 9: 550},
		},
		{
			name:   "after the last card",
			ids:    []int64{11, 9, 10},
			after:  30,
			target: []int64{27, 29, 30, 11, 9, 10},
			other:  []int64{12, 31},
		},
		{
			name:   "from several buckets",
			ids:    []int64{31, 11, 1, 12, 9},
			after:  27,
			target: []int64{27, 31, 11, 1, 12, 9, 29, 30},
			source: []int64{10},
		},
		{
			name:   "mix of cards already in the bucket and cards from others",
			ids:    []int64{31, 30, 9, 27},
			after:  29,
			target: []int64{29, 31, 30, 9, 27},
			source: []int64{10, 11},
			other:  []int64{12},
		},
		{
			name:   "the next card is a moved one, so the following unmoved card bounds the gap",
			ids:    []int64{29, 9},
			after:  27,
			target: []int64{27, 29, 9, 30},
			source: []int64{10, 11},
			other:  []int64{12, 31},
			// Between 27@100 and 30@700.
			wantFrom: map[int64]float64{29: 300, 9: 500},
		},
		{
			name:   "reorder within the bucket to the top",
			ids:    []int64{30, 29},
			target: []int64{30, 29, 27},
			source: []int64{9, 10, 11},
			other:  []int64{12, 31},
		},
		{
			name:   "reorder within the bucket to the bottom",
			ids:    []int64{29, 27},
			after:  30,
			target: []int64{30, 29, 27},
			source: []int64{9, 10, 11},
			other:  []int64{12, 31},
		},
		{
			name:   "reorder every card of the bucket",
			ids:    []int64{29, 30, 27},
			target: []int64{29, 30, 27},
			source: []int64{9, 10, 11},
			other:  []int64{12, 31},
		},
		{
			name:   "a single card",
			ids:    []int64{10},
			after:  29,
			target: []int64{27, 29, 10, 30},
			source: []int64{9, 11},
			other:  []int64{12, 31},
		},
		{
			name:   "duplicate ids move once, the first one sets the order",
			ids:    []int64{11, 9, 11, 10, 9},
			after:  27,
			target: []int64{27, 11, 9, 10, 29, 30},
			other:  []int64{12, 31},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			b := newMoveBoard(t, s)
			before := takeMoveSnapshot(t, s)

			bt := mustBulkMove(t, s, tc.ids, b.target, tc.after)
			require.NoError(t, s.Commit())

			assertMoveOrder(t, s, b.target, tc.target...)
			assertMoveOrder(t, s, b.source, tc.source...)
			assertMoveOrder(t, s, b.other, tc.other...)
			assertUniqueViewPositions(t, s)

			after := takeMoveSnapshot(t, s)
			for id, position := range before.Positions {
				if !slices.Contains(tc.ids, id) {
					assert.InDelta(t, position, after.Positions[id], 0, "task %d was not moved", id)
				}
			}
			for id, position := range tc.wantFrom {
				assert.InDelta(t, position, after.Positions[id], 0.0001, "task %d", id)
			}

			wantReturned := []int64{}
			for _, id := range tc.ids {
				if !slices.Contains(wantReturned, id) {
					wantReturned = append(wantReturned, id)
				}
			}
			returned := []int64{}
			for _, task := range bt.Tasks {
				returned = append(returned, task.ID)
				assert.Equal(t, b.target, task.BucketID)
				assert.InDelta(t, after.Positions[task.ID], task.Position, 0.0001, "task %d", task.ID)
				assert.NotEmpty(t, task.Title)
				assert.Equal(t, int64(1), task.ProjectID)
			}
			assert.Equal(t, wantReturned, returned)
		})
	}
}

func TestBulkTask_BucketMove_OrderSpecialCases(t *testing.T) {
	t.Run("into an empty bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		newMoveBoard(t, s)
		empty := addMoveBucket(t, s, moveView, "empty")

		mustBulkMove(t, s, []int64{31, 9, 27}, empty, 0)
		require.NoError(t, s.Commit())
		assertMoveOrder(t, s, empty, 31, 9, 27)
		assertUniqueViewPositions(t, s)
	})

	t.Run("a task without a bucket in the view", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)

		// Task 47 has neither a bucket nor a position in view 4.
		mustBulkMove(t, s, []int64{47, 9}, b.target, 27)
		require.NoError(t, s.Commit())
		assertMoveOrder(t, s, b.target, 27, 47, 9, 29, 30)
	})

	t.Run("a computed position taken in another bucket is resolved", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)
		// Two cards between 250 and 700 land on 400 and 550.
		setMovePosition(t, s, 31, 400)

		mustBulkMove(t, s, []int64{11, 9}, b.target, 29)
		require.NoError(t, s.Commit())
		assertMoveOrder(t, s, b.target, 27, 29, 11, 9, 30)
		assertMoveOrder(t, s, b.other, 12, 31)
		assertUniqueViewPositions(t, s)
	})

	t.Run("no card of the view has a position", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// The fixtures hold no positions for view 4; bucket 2 has the tasks 3, 4 and 5.
		mustBulkMove(t, s, []int64{5}, 2, 3)
		require.NoError(t, s.Commit())
		assertMoveOrder(t, s, 2, 3, 5, 4)
	})

	t.Run("a card without a position stays where the board shows it", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)
		_, err := s.Where("task_id = ? AND project_view_id = ?", 29, moveView).Delete(&TaskPosition{})
		require.NoError(t, err)

		shown := func() (ids []int64) {
			tc := &TaskCollection{ProjectID: 1, ProjectViewID: moveView}
			result, _, _, err := tc.ReadAll(s, &user.User{ID: 1}, "", 1, 50)
			require.NoError(t, err)
			for _, bucket := range result.([]*Bucket) {
				if bucket.ID != b.target {
					continue
				}
				for _, task := range bucket.Tasks {
					ids = append(ids, task.ID)
				}
			}
			return ids
		}
		require.Equal(t, []int64{27, 30, 29}, shown())

		mustBulkMove(t, s, []int64{9}, b.target, 27)
		require.NoError(t, s.Commit())
		assert.Equal(t, []int64{27, 9, 30, 29}, shown())
	})
}

func TestBulkTask_BucketMove_TightGap(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup map[int64]float64
		ids   []int64
		after int64
		want  []int64
	}{
		{
			name:  "no room for a single card",
			setup: map[int64]float64{27: 100, 29: 100.005},
			ids:   []int64{11},
			after: 27,
			want:  []int64{27, 11, 29, 30},
		},
		{
			name:  "room for one card but not for four",
			setup: map[int64]float64{27: 100, 29: 100.03},
			ids:   []int64{11, 31, 9, 10},
			after: 27,
			want:  []int64{27, 11, 31, 9, 10, 29, 30},
		},
		{
			name:  "neighbours share a position",
			setup: map[int64]float64{27: 100, 29: 100},
			ids:   []int64{11, 9},
			after: 27,
			want:  []int64{27, 11, 9, 29, 30},
		},
		{
			name:  "no room above the first card",
			setup: map[int64]float64{27: 0.01},
			ids:   []int64{11, 9},
			want:  []int64{11, 9, 27, 29, 30},
		},
		{
			name:  "a moved card sits inside the gap",
			setup: map[int64]float64{27: 100, 29: 100.004, 30: 100.008},
			ids:   []int64{11, 29},
			after: 27,
			want:  []int64{27, 11, 29, 30},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			b := newMoveBoard(t, s)
			for id, position := range tc.setup {
				setMovePosition(t, s, id, position)
			}
			wantOther := []int64{}
			for _, id := range []int64{12, 31} {
				if !slices.Contains(tc.ids, id) {
					wantOther = append(wantOther, id)
				}
			}

			bt := mustBulkMove(t, s, tc.ids, b.target, tc.after)
			require.NoError(t, s.Commit())

			assertMoveOrder(t, s, b.target, tc.want...)
			assertMoveOrder(t, s, b.other, wantOther...)
			assertUniqueViewPositions(t, s)

			positions := takeMoveSnapshot(t, s).Positions
			require.Len(t, bt.Tasks, len(tc.ids))
			for i, task := range bt.Tasks {
				assert.Equal(t, tc.ids[i], task.ID)
				assert.InDelta(t, positions[task.ID], task.Position, 0.0001, "task %d", task.ID)
			}
		})
	}
}

func TestBulkTask_BucketMove_ManyTasks(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	b := newMoveBoard(t, s)

	ids := make([]int64, 0, MaxTasksPerBulkUpdate)
	for i := range MaxTasksPerBulkUpdate {
		task := &Task{
			Title:       "many",
			ProjectID:   1,
			Index:       int64(1000 + i),
			CreatedByID: 1,
		}
		_, err := s.Insert(task)
		require.NoError(t, err)
		seatMoveTask(t, s, task.ID, b.source, float64(2000+3*i))
		ids = append(ids, task.ID)
	}
	slices.Reverse(ids)

	bt := mustBulkMove(t, s, ids, b.target, 29)
	require.NoError(t, s.Commit())

	want := append([]int64{27, 29}, ids...)
	assertMoveOrder(t, s, b.target, append(want, 30)...)
	assertMoveOrder(t, s, b.source, 9, 10, 11)
	assertUniqueViewPositions(t, s)
	assert.Len(t, bt.Tasks, MaxTasksPerBulkUpdate)
}

func TestBulkTask_BucketMove_Done(t *testing.T) {
	t.Run("into the done bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		newMoveBoard(t, s)
		second := addSecondBoard(t, s)
		require.NotEqual(t, second.DoneBucketID, moveBucketOf(t, s, 9, second.ID))

		bt := mustBulkMove(t, s, []int64{31, 9}, moveDoneBucket, 0)
		require.NoError(t, s.Commit())

		assertMoveOrder(t, s, moveDoneBucket, 31, 9, 2, 6, 7, 8)
		for i, id := range []int64{31, 9} {
			stored := storedMoveTask(t, s, id)
			assert.True(t, stored.Done)
			assert.WithinDuration(t, time.Now(), stored.DoneAt, time.Minute)
			assert.Equal(t, second.DoneBucketID, moveBucketOf(t, s, id, second.ID))

			assert.True(t, bt.Tasks[i].Done)
			assert.Equal(t, stored.DoneAt.Unix(), bt.Tasks[i].DoneAt.Unix())
			assert.Equal(t, moveDoneBucket, bt.Tasks[i].BucketID)
		}
		assert.NotEqual(t, second.DoneBucketID, moveBucketOf(t, s, 10, second.ID), "a task outside the request must stay")
	})

	t.Run("a task which is done already keeps its done date", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		newMoveBoard(t, s)
		doneAt := time.Date(2020, 3, 4, 5, 6, 7, 0, time.UTC)
		updateMoveTask(t, s, 9, &Task{Done: true, DoneAt: doneAt}, "done", "done_at")

		bt := mustBulkMove(t, s, []int64{9}, moveDoneBucket, 0)
		require.NoError(t, s.Commit())
		stored := storedMoveTask(t, s, 9)
		assert.True(t, stored.Done)
		assert.Equal(t, doneAt.Unix(), stored.DoneAt.Unix())
		assert.Equal(t, doneAt.Unix(), bt.Tasks[0].DoneAt.Unix())
	})

	t.Run("out of the done bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)
		updateMoveTask(t, s, 2, &Task{DoneAt: time.Date(2020, 3, 4, 5, 6, 7, 0, time.UTC)}, "done_at")

		// Task 6 is open although it is in the done bucket.
		bt := mustBulkMove(t, s, []int64{6, 2, 9}, b.target, 27)
		require.NoError(t, s.Commit())

		assertMoveOrder(t, s, b.target, 27, 6, 2, 9, 29, 30)
		for i, id := range []int64{6, 2, 9} {
			stored := storedMoveTask(t, s, id)
			assert.False(t, stored.Done)
			assert.True(t, stored.DoneAt.IsZero())
			assert.False(t, bt.Tasks[i].Done)
			assert.True(t, bt.Tasks[i].DoneAt.IsZero())
		}
	})

	t.Run("a repeating task into the done bucket is rescheduled, routed back and keeps its position", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)
		updateMoveTask(t, s, 28, &Task{RepeatAfter: yearInSeconds}, "repeat_after")
		seatMoveTask(t, s, 28, b.source, 333)
		before := storedMoveTask(t, s, 28)

		bt := mustBulkMove(t, s, []int64{31, 28, 9}, moveDoneBucket, 2)
		require.NoError(t, s.Commit())

		assertMoveOrder(t, s, moveDoneBucket, 2, 31, 9, 6, 7, 8)
		assert.Equal(t, moveDefaultBucket, moveBucketOf(t, s, 28, moveView))
		assert.InDelta(t, 333, takeMoveSnapshot(t, s).Positions[28], 0)

		stored := storedMoveTask(t, s, 28)
		assert.False(t, stored.Done)
		assert.True(t, stored.DueDate.After(time.Now()))
		assert.Equal(t, before.DueDate.Sub(before.StartDate), stored.DueDate.Sub(stored.StartDate))
		assert.Equal(t, before.EndDate.Sub(before.DueDate), stored.EndDate.Sub(stored.DueDate))

		require.Len(t, bt.Tasks, 3)
		returned := bt.Tasks[1]
		assert.Equal(t, int64(28), returned.ID)
		assert.Equal(t, moveDefaultBucket, returned.BucketID)
		assert.InDelta(t, 333, returned.Position, 0)
		assert.False(t, returned.Done)
		assert.Equal(t, stored.DueDate.Unix(), returned.DueDate.Unix())
		assert.Equal(t, stored.StartDate.Unix(), returned.StartDate.Unix())
		assert.Equal(t, stored.EndDate.Unix(), returned.EndDate.Unix())
		assert.True(t, bt.Tasks[0].Done)
		assert.True(t, bt.Tasks[2].Done)
	})

	t.Run("only repeating tasks into the done bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		newMoveBoard(t, s)
		before := takeMoveSnapshot(t, s)

		mustBulkMove(t, s, []int64{28}, moveDoneBucket, 0)
		require.NoError(t, s.Commit())
		assertMoveOrder(t, s, moveDoneBucket, 2, 6, 7, 8)
		assert.Equal(t, before.Positions, takeMoveSnapshot(t, s).Positions)
	})
}

// Moving a group must leave the same state behind as dragging the cards one by one.
func TestBulkTask_BucketMove_SameAsSingleMoves(t *testing.T) {
	u := &user.User{ID: 1}

	dueReminder := func(t *testing.T, s *xorm.Session) {
		t.Helper()
		updateMoveTask(t, s, 28, &Task{
			RepeatAfter: yearInSeconds,
			Description: `<ul data-type="taskList"><li data-checked="true">a</li></ul>`,
		}, "repeat_after", "description")
		_, err := s.Insert(&TaskReminder{
			TaskID:         28,
			Reminder:       time.Date(2018, 12, 2, 21, 25, 24, 0, time.UTC),
			RelativeTo:     ReminderRelationDueDate,
			RelativePeriod: -3600,
		})
		require.NoError(t, err)
		_, err = s.Insert(&TaskReminder{
			TaskID:   28,
			Reminder: time.Date(2018, 11, 20, 8, 0, 0, 0, time.UTC),
		})
		require.NoError(t, err)
	}

	for _, tc := range []struct {
		name  string
		ids   []int64
		setup func(t *testing.T, s *xorm.Session, b *moveBoard)
		// A bucket of the board by default the target.
		bucket func(b *moveBoard) int64
	}{
		{
			name:   "between ordinary buckets",
			ids:    []int64{9, 31, 27, 1},
			bucket: func(b *moveBoard) int64 { return b.target },
		},
		{
			name: "into the done bucket",
			ids:  []int64{9, 2, 31, 6},
		},
		{
			name: "into the done bucket with a second board",
			ids:  []int64{9, 2, 28, 31},
			setup: func(t *testing.T, s *xorm.Session, _ *moveBoard) {
				dueReminder(t, s)
				addSecondBoard(t, s)
			},
		},
		{
			name: "a done card from an ordinary bucket into the done bucket with a second board",
			ids:  []int64{9, 10},
			setup: func(t *testing.T, s *xorm.Session, _ *moveBoard) {
				addSecondBoard(t, s)
				updateMoveTask(t, s, 9, &Task{Done: true, DoneAt: time.Date(2020, 3, 4, 5, 6, 7, 0, time.UTC)}, "done", "done_at")
			},
		},
		{
			name:   "a done card between ordinary buckets",
			ids:    []int64{9, 10},
			bucket: func(b *moveBoard) int64 { return b.target },
			setup: func(t *testing.T, s *xorm.Session, _ *moveBoard) {
				updateMoveTask(t, s, 9, &Task{Done: true, DoneAt: time.Date(2020, 3, 4, 5, 6, 7, 0, time.UTC)}, "done", "done_at")
			},
		},
		{
			name:   "out of the done bucket with a second board",
			ids:    []int64{2, 6, 9},
			bucket: func(b *moveBoard) int64 { return b.target },
			setup: func(t *testing.T, s *xorm.Session, _ *moveBoard) {
				addSecondBoard(t, s)
				updateMoveTask(t, s, 2, &Task{DoneAt: time.Date(2020, 3, 4, 5, 6, 7, 0, time.UTC)}, "done_at")
			},
		},
		{
			name:   "a done repeating card out of the done bucket",
			ids:    []int64{28, 9},
			bucket: func(b *moveBoard) int64 { return b.target },
			setup: func(t *testing.T, s *xorm.Session, _ *moveBoard) {
				dueReminder(t, s)
				updateMoveTask(t, s, 28, &Task{Done: true, DoneAt: time.Date(2020, 3, 4, 5, 6, 7, 0, time.UTC)}, "done", "done_at")
				seatMoveTask(t, s, 28, moveDoneBucket, 444)
			},
		},
		{
			name: "a repeating card from another bucket goes to the default bucket",
			ids:  []int64{28, 9},
			setup: func(t *testing.T, s *xorm.Session, b *moveBoard) {
				dueReminder(t, s)
				seatMoveTask(t, s, 28, b.source, 444)
			},
		},
		{
			name: "a repeating card from the default bucket",
			ids:  []int64{9, 28},
			setup: func(t *testing.T, s *xorm.Session, _ *moveBoard) {
				dueReminder(t, s)
			},
		},
		{
			name: "repeating cards on a board without a default bucket stay in their buckets",
			ids:  []int64{28, 9, 12},
			setup: func(t *testing.T, s *xorm.Session, b *moveBoard) {
				dueReminder(t, s)
				seatMoveTask(t, s, 28, b.source, 444)
				updateMoveTask(t, s, 12, &Task{RepeatAfter: yearInSeconds}, "repeat_after")
				updateMoveView(t, s, &ProjectView{}, "default_bucket_id")
			},
		},
		{
			name: "a repeating card without a bucket on a board without a default bucket",
			ids:  []int64{47, 9},
			setup: func(t *testing.T, s *xorm.Session, _ *moveBoard) {
				updateMoveTask(t, s, 47, &Task{RepeatAfter: yearInSeconds}, "repeat_after")
				updateMoveView(t, s, &ProjectView{}, "default_bucket_id")
			},
		},
		{
			name: "an open repeating card already in the done bucket",
			ids:  []int64{28, 9},
			setup: func(t *testing.T, s *xorm.Session, _ *moveBoard) {
				dueReminder(t, s)
				seatMoveTask(t, s, 28, moveDoneBucket, 444)
			},
		},
		{
			name: "a monthly repeating card",
			ids:  []int64{28, 27},
			setup: func(t *testing.T, s *xorm.Session, _ *moveBoard) {
				updateMoveTask(t, s, 28, &Task{RepeatMode: TaskRepeatModeMonth}, "repeat_after", "repeat_mode")
				updateMoveTask(t, s, 27, &Task{RepeatMode: TaskRepeatModeMonth}, "repeat_mode")
			},
		},
		{
			name: "a repeating card whose default bucket is full",
			ids:  []int64{28, 9},
			setup: func(t *testing.T, s *xorm.Session, b *moveBoard) {
				dueReminder(t, s)
				seatMoveTask(t, s, 28, b.source, 444)
				setMoveLimit(t, s, moveDefaultBucket, 1)
			},
		},
		{
			name: "a board without a done bucket",
			ids:  []int64{28, 9, 2},
			setup: func(t *testing.T, s *xorm.Session, _ *moveBoard) {
				addSecondBoard(t, s)
				updateMoveView(t, s, &ProjectView{}, "done_bucket_id")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := func(move func(s *xorm.Session, bucketID int64)) (map[int64]moveTaskState, []int64) {
				db.LoadAndAssertFixtures(t)
				events.ClearDispatchedEvents()
				s := db.NewSession()
				defer s.Close()
				b := newMoveBoard(t, s)
				if tc.setup != nil {
					tc.setup(t, s, b)
				}
				bucketID := moveDoneBucket
				if tc.bucket != nil {
					bucketID = tc.bucket(b)
				}
				require.NoError(t, s.Commit())
				events.DispatchPending(context.Background(), s)
				events.ClearDispatchedEvents()

				move(s, bucketID)
				require.NoError(t, s.Commit())
				return moveOutcome(t, s), dispatchedMoveTaskIDs(s)
			}

			single, singleEvents := run(func(s *xorm.Session, bucketID int64) {
				for _, id := range tc.ids {
					tb := &TaskBucket{
						TaskID:        id,
						BucketID:      bucketID,
						ProjectViewID: moveView,
						ProjectID:     1,
					}
					can, err := tb.CanUpdate(s, u)
					require.NoError(t, err)
					require.True(t, can)
					require.NoError(t, tb.Update(s, u))
				}
			})
			bulk, bulkEvents := run(func(s *xorm.Session, bucketID int64) {
				mustBulkMove(t, s, tc.ids, bucketID, 0)
			})

			assert.Equal(t, single, bulk)
			assert.Equal(t, singleEvents, bulkEvents)
		})
	}
}

func TestBulkTask_BucketMove_Limit(t *testing.T) {
	u := &user.User{ID: 1}

	for _, tc := range []struct {
		name  string
		limit int64
		ids   []int64
		// Into the done bucket (tasks 2, 6, 7 and 8) instead of the target (27, 29 and 30).
		done     bool
		exceeded bool
	}{
		{name: "up to the limit", limit: 5, ids: []int64{9, 10}},
		{name: "one over the limit", limit: 4, ids: []int64{9, 10}, exceeded: true},
		{name: "a full bucket", limit: 3, ids: []int64{9}, exceeded: true},
		{name: "reordering a full bucket", limit: 3, ids: []int64{30, 27}},
		{name: "reordering a bucket over its limit", limit: 1, ids: []int64{30, 27}},
		{name: "cards already there do not count", limit: 4, ids: []int64{30, 9, 27}},
		{name: "cards already there do not make room", limit: 3, ids: []int64{30, 9, 27}, exceeded: true},
		{name: "duplicate ids count once", limit: 4, ids: []int64{9, 9, 9}},
		{name: "a repeating card into the full done bucket", limit: 4, ids: []int64{28}, done: true},
		{name: "repeating cards do not count", limit: 5, ids: []int64{28, 9}, done: true},
		{name: "repeating cards do not make room", limit: 5, ids: []int64{9, 28, 10}, done: true, exceeded: true},
		{name: "an open card into the full done bucket", limit: 4, ids: []int64{9}, done: true, exceeded: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			events.ClearDispatchedEvents()
			s := db.NewSession()
			defer s.Close()
			b := newMoveBoard(t, s)
			bucketID, held := b.target, []int64{27, 29, 30}
			if tc.done {
				bucketID, held = moveDoneBucket, []int64{2, 6, 7, 8}
			}
			setMoveLimit(t, s, bucketID, tc.limit)
			require.NoError(t, s.Commit())
			before := takeMoveSnapshot(t, s)

			err := runBulkMove(s, u, newBucketMove(tc.ids, bucketID, 0))
			if tc.exceeded {
				require.True(t, IsErrBucketLimitExceeded(err), "got %T: %v", err, err)
				assert.Equal(t, bucketID, err.(ErrBucketLimitExceeded).BucketID)
				// Checked before the caller rolls back: the limit is checked up front.
				assert.Equal(t, before, takeMoveSnapshot(t, s))
				assert.Empty(t, dispatchedMoveTaskIDs(s))
				return
			}
			require.NoError(t, err)
			require.NoError(t, s.Commit())
			for _, id := range tc.ids {
				if id == 28 {
					continue
				}
				if !slices.Contains(held, id) {
					held = append(held, id)
				}
			}
			order, _ := moveBucketOrder(t, s, moveView, bucketID)
			assert.ElementsMatch(t, held, order)
		})
	}
}

func TestBulkTask_BucketMove_LimitInFilteredView(t *testing.T) {
	u := &user.User{ID: 1}
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	b := newMoveBoard(t, s)
	updateMoveView(t, s, &ProjectView{Filter: &TaskCollection{Filter: "done = false"}}, "filter")
	setMoveLimit(t, s, b.target, 3)
	// One of the three cards no longer matches, which leaves room for one.
	updateMoveTask(t, s, 27, &Task{Done: true}, "done")

	err := runBulkMove(s, u, newBucketMove([]int64{9, 10}, b.target, 0))
	require.True(t, IsErrBucketLimitExceeded(err), "got %T: %v", err, err)
	mustBulkMove(t, s, []int64{9}, b.target, 0)
	require.NoError(t, s.Commit())
	assertMoveOrder(t, s, b.target, 9, 27, 29, 30)
}

func TestBulkTask_BucketMove_Validation(t *testing.T) {
	u := &user.User{ID: 1}

	for _, tc := range []struct {
		name  string
		build func(t *testing.T, s *xorm.Session, b *moveBoard) *BulkTaskUpdate
		is    func(error) bool
	}{
		{
			name: "after_task_id in another bucket",
			build: func(_ *testing.T, _ *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				return newBucketMove([]int64{9}, b.target, 12)
			},
			is: IsErrInvalidData,
		},
		{
			name: "after_task_id among the moved tasks",
			build: func(_ *testing.T, _ *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				return newBucketMove([]int64{9, 27}, b.target, 27)
			},
			is: IsErrInvalidData,
		},
		{
			name: "after_task_id does not exist",
			build: func(_ *testing.T, _ *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				return newBucketMove([]int64{9}, b.target, 99999)
			},
			is: IsErrInvalidData,
		},
		{
			name: "after_task_id is negative",
			build: func(_ *testing.T, _ *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				return newBucketMove([]int64{9}, b.target, -1)
			},
			is: IsErrInvalidData,
		},
		{
			name: "after_task_id in a bucket of another view",
			build: func(t *testing.T, s *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				// Task 47 only has a bucket on the second board.
				second := addSecondBoard(t, s)
				moveBucketOf(t, s, 47, second.ID)
				return newBucketMove([]int64{9}, b.target, 47)
			},
			is: IsErrInvalidData,
		},
		{
			name: "bad after_task_id although every task is routed elsewhere",
			build: func(_ *testing.T, _ *xorm.Session, _ *moveBoard) *BulkTaskUpdate {
				return newBucketMove([]int64{28}, moveDoneBucket, 9)
			},
			is: IsErrInvalidData,
		},
		{
			name: "bucket does not exist",
			build: func(_ *testing.T, _ *xorm.Session, _ *moveBoard) *BulkTaskUpdate {
				return newBucketMove([]int64{9}, 99999, 0)
			},
			is: IsErrBucketDoesNotExist,
		},
		{
			name: "no bucket",
			build: func(_ *testing.T, _ *xorm.Session, _ *moveBoard) *BulkTaskUpdate {
				return newBucketMove([]int64{9}, 0, 0)
			},
			is: IsErrBucketDoesNotExist,
		},
		{
			name: "bucket in a list view",
			build: func(t *testing.T, s *xorm.Session, _ *moveBoard) *BulkTaskUpdate {
				return newBucketMove([]int64{9}, addMoveBucket(t, s, 1, "list"), 0)
			},
			is: IsErrBucketNotInManualKanbanView,
		},
		{
			name: "bucket in a kanban view with filter buckets",
			build: func(t *testing.T, s *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				updateMoveView(t, s, &ProjectView{BucketConfigurationMode: BucketConfigurationModeFilter}, "bucket_configuration_mode")
				return newBucketMove([]int64{9}, b.target, 0)
			},
			is: IsErrBucketNotInManualKanbanView,
		},
		{
			name: "combined with fields",
			build: func(_ *testing.T, _ *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				bt := newBucketMove([]int64{9}, b.target, 0)
				bt.Fields = []string{"title"}
				bt.Values = &Task{Title: "retitled"}
				return bt
			},
			is: IsErrInvalidData,
		},
		{
			name: "combined with label changes",
			build: func(_ *testing.T, _ *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				bt := newBucketMove([]int64{9}, b.target, 0)
				bt.LabelChanges = &BulkTaskLabelChanges{Add: []int64{4}}
				return bt
			},
			is: IsErrInvalidData,
		},
		{
			name: "too many tasks",
			build: func(_ *testing.T, _ *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				return newBucketMove(slices.Repeat([]int64{9}, MaxTasksPerBulkUpdate+1), b.target, 0)
			},
			is: IsErrBulkTaskUpdateTooManyTasks,
		},
		{
			name: "no tasks",
			build: func(_ *testing.T, _ *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				return newBucketMove(nil, b.target, 0)
			},
			is: func(err error) bool {
				_, is := err.(ErrBulkTasksNeedAtLeastOne)
				return is
			},
		},
		{
			name: "one task does not exist",
			build: func(_ *testing.T, _ *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				return newBucketMove([]int64{9, 99999}, b.target, 0)
			},
			is: IsErrTaskDoesNotExist,
		},
		{
			name: "one task is in the trash",
			build: func(_ *testing.T, _ *xorm.Session, b *moveBoard) *BulkTaskUpdate {
				return newBucketMove([]int64{9, 51}, b.target, 0)
			},
			is: IsErrTaskDoesNotExist,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			b := newMoveBoard(t, s)
			bt := tc.build(t, s, b)
			require.NoError(t, s.Commit())
			before := takeMoveSnapshot(t, s)

			err := runBulkMove(s, u, bt)
			require.Error(t, err)
			assert.True(t, tc.is(err), "got %T: %v", err, err)
			assert.Equal(t, before, takeMoveSnapshot(t, s))
		})
	}

	t.Run("empty fields and label changes are fine", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)

		bt := newBucketMove([]int64{9}, b.target, 0)
		bt.Fields = []string{}
		bt.LabelChanges = &BulkTaskLabelChanges{Add: []int64{}}
		bt.Values = &Task{Title: "must not be written"}
		require.NoError(t, runBulkMove(s, u, bt))
		require.NoError(t, s.Commit())
		assertMoveOrder(t, s, b.target, 9, 27, 29, 30)
		assert.Equal(t, "task #9 with start and end date", storedMoveTask(t, s, 9).Title)
	})

	t.Run("exactly at the task limit", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)
		mustBulkMove(t, s, slices.Repeat([]int64{9}, MaxTasksPerBulkUpdate), b.target, 0)
		assertMoveOrder(t, s, b.target, 9, 27, 29, 30)
	})
}

func TestBulkTask_BucketMove_Permissions(t *testing.T) {
	shareProject := func(t *testing.T, s *xorm.Session, projectID, userID int64, permission Permission) {
		t.Helper()
		_, err := s.Insert(&ProjectUser{
			UserID:     userID,
			ProjectID:  projectID,
			Permission: permission,
		})
		require.NoError(t, err)
	}

	for _, tc := range []struct {
		name    string
		auth    web.Auth
		ids     []int64
		bucket  int64 // the target bucket if 0
		setup   func(t *testing.T, s *xorm.Session)
		allowed bool
	}{
		{
			name:    "owner",
			auth:    &user.User{ID: 1},
			ids:     []int64{9, 31},
			allowed: true,
		},
		{
			name: "user with write access",
			auth: &user.User{ID: 13},
			ids:  []int64{9, 31},
			setup: func(t *testing.T, s *xorm.Session) {
				shareProject(t, s, 1, 13, PermissionWrite)
			},
			allowed: true,
		},
		{
			name: "read-only user",
			auth: &user.User{ID: 13},
			ids:  []int64{9, 31},
			setup: func(t *testing.T, s *xorm.Session) {
				shareProject(t, s, 1, 13, PermissionRead)
			},
		},
		{
			name: "unrelated user",
			auth: &user.User{ID: 13},
			ids:  []int64{9, 31},
		},
		{
			name:    "write link share",
			auth:    &LinkSharing{ID: 1, ProjectID: 1, Permission: PermissionWrite},
			ids:     []int64{9, 31},
			allowed: true,
		},
		{
			name: "read-only link share",
			auth: &LinkSharing{ID: 1, ProjectID: 1, Permission: PermissionRead},
			ids:  []int64{9, 31},
		},
		{
			name: "one task in a project without write access",
			auth: &user.User{ID: 1},
			ids:  []int64{9, 32},
		},
		{
			name: "one task in a writable project does not fit the view",
			auth: &user.User{ID: 1},
			ids:  []int64{9, 19},
		},
		{
			name: "one task in a writable subproject does not fit the view",
			auth: &user.User{ID: 1},
			ids:  []int64{9, 19},
			setup: func(t *testing.T, s *xorm.Session) {
				_, err := s.Insert(&ProjectAncestor{AncestorID: 1, ProjectID: 10, Depth: 1})
				require.NoError(t, err)
			},
		},
		{
			name:   "bucket in a read-only project",
			auth:   &user.User{ID: 1},
			ids:    []int64{32},
			bucket: 21,
		},
		{
			name:   "bucket in a writable project the tasks are not in",
			auth:   &user.User{ID: 1},
			ids:    []int64{9},
			bucket: 10,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			b := newMoveBoard(t, s)
			if tc.setup != nil {
				tc.setup(t, s)
			}
			bucketID := tc.bucket
			if bucketID == 0 {
				bucketID = b.target
			}

			bt := newBucketMove(tc.ids, bucketID, 0)
			can, err := bt.CanUpdate(s, tc.auth)
			require.NoError(t, err)
			assert.Equal(t, tc.allowed, can)
			if tc.allowed {
				require.NoError(t, bt.Update(s, tc.auth))
				assertMoveOrder(t, s, b.target, append(slices.Clone(tc.ids), 27, 29, 30)...)
			}
		})
	}

	t.Run("the kind of a view without access is not revealed", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		// View 5 is the list view of project 2, which user 1 cannot see.
		bucketID := addMoveBucket(t, s, 5, "list")

		can, err := newBucketMove([]int64{9}, bucketID, 0).CanUpdate(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.False(t, can)
	})

	t.Run("archived project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)
		_, err := s.ID(1).Cols("is_archived").Update(&Project{IsArchived: true})
		require.NoError(t, err)

		can, err := newBucketMove([]int64{9}, b.target, 0).CanUpdate(s, &user.User{ID: 1})
		assert.False(t, can)
		assert.True(t, IsErrProjectIsArchived(err), "got %T: %v", err, err)
	})

	t.Run("task moved out of the view's project after the permission check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		u := &user.User{ID: 1}
		b := newMoveBoard(t, s)

		bt := newBucketMove([]int64{31, 9}, b.target, 0)
		can, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, can)

		// User 1 can write to project 10 through a share, so only the view fit fails.
		updateMoveTask(t, s, 9, &Task{ProjectID: 10, Index: 9999}, "project_id", "index")

		require.ErrorIs(t, bt.Update(s, u), ErrGenericForbidden{})
		assertMoveOrder(t, s, b.target, 27, 29, 30)
	})
}

func TestBulkTask_BucketMove_SavedFilter(t *testing.T) {
	u := &user.User{ID: 1}

	savedFilterBucket := func(t *testing.T, s *xorm.Session, limit int64) *Bucket {
		t.Helper()
		sf := &SavedFilter{
			Title:   "undone",
			Filters: &TaskCollection{Filter: "done = false"},
		}
		require.NoError(t, sf.Create(s, u))
		projectID := getProjectIDFromSavedFilterID(sf.ID)
		view := &ProjectView{}
		has, err := s.Where("project_id = ? AND view_kind = ?", projectID, ProjectViewKindKanban).Get(view)
		require.NoError(t, err)
		require.True(t, has)
		bucket := &Bucket{
			Title:         "target",
			ProjectViewID: view.ID,
			ProjectID:     projectID,
			Limit:         limit,
		}
		require.NoError(t, bucket.Create(s, u))
		return bucket
	}

	t.Run("matching tasks of several projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bucket := savedFilterBucket(t, s, 0)

		mustBulkMove(t, s, []int64{19, 1}, bucket.ID, 0)
		mustBulkMove(t, s, []int64{20, 9}, bucket.ID, 19)
		require.NoError(t, s.Commit())
		order, _ := moveBucketOrder(t, s, bucket.ProjectViewID, bucket.ID)
		assert.Equal(t, []int64{19, 20, 9, 1}, order)
		assert.Equal(t, moveDefaultBucket, moveBucketOf(t, s, 1, moveView), "the project's own board must not change")
	})

	t.Run("one task does not match the filter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bucket := savedFilterBucket(t, s, 0)

		can, err := newBucketMove([]int64{1, 2}, bucket.ID, 0).CanUpdate(s, u)
		require.NoError(t, err)
		assert.False(t, can)
	})

	t.Run("one task is readable only", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bucket := savedFilterBucket(t, s, 0)

		can, err := newBucketMove([]int64{1, 32}, bucket.ID, 0).CanUpdate(s, u)
		require.NoError(t, err)
		assert.False(t, can)
	})

	t.Run("somebody else's filter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bucket := savedFilterBucket(t, s, 0)

		// User 6 can write to task 19.
		can, err := newBucketMove([]int64{19}, bucket.ID, 0).CanUpdate(s, &user.User{ID: 6})
		require.NoError(t, err)
		assert.False(t, can)
	})

	t.Run("a stale card without a position does not cause a recalculation", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bucket := savedFilterBucket(t, s, 0)
		mustBulkMove(t, s, []int64{1, 9, 10}, bucket.ID, 0)
		// Task 9 stays in the bucket after it stopped matching, recalculations drop its position.
		updateMoveTask(t, s, 9, &Task{Done: true}, "done")
		_, err := s.Where("task_id = ? AND project_view_id = ?", 9, bucket.ProjectViewID).Delete(&TaskPosition{})
		require.NoError(t, err)
		before := positionsForTasks(t, s, bucket.ProjectViewID, []int64{1, 10, 12, 31})

		mustBulkMove(t, s, []int64{11}, bucket.ID, 1)
		require.NoError(t, s.Commit())
		order, _ := moveBucketOrder(t, s, bucket.ProjectViewID, bucket.ID)
		assert.Equal(t, []int64{1, 11, 10}, order)
		assert.Equal(t, before, positionsForTasks(t, s, bucket.ProjectViewID, []int64{1, 10, 12, 31}))
	})

	t.Run("the limit counts only tasks which still match", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bucket := savedFilterBucket(t, s, 2)
		mustBulkMove(t, s, []int64{1, 9}, bucket.ID, 0)
		updateMoveTask(t, s, 9, &Task{Done: true}, "done")

		err := runBulkMove(s, u, newBucketMove([]int64{10, 11}, bucket.ID, 0))
		require.True(t, IsErrBucketLimitExceeded(err), "got %T: %v", err, err)
		mustBulkMove(t, s, []int64{10}, bucket.ID, 0)
	})
}

func TestBulkTask_BucketMove_Events(t *testing.T) {
	for _, tc := range []struct {
		name string
		ids  []int64
		done bool
		want []int64
	}{
		{
			name: "only cards which change their bucket",
			ids:  []int64{30, 9, 27, 31, 9},
			want: []int64{9, 31},
		},
		{
			name: "none when reordering",
			ids:  []int64{30, 27},
		},
		{
			// Task 28 returns to its bucket, but with new dates.
			name: "done changes and rescheduled tasks",
			ids:  []int64{28, 9, 6},
			done: true,
			want: []int64{9, 28},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			b := newMoveBoard(t, s)
			require.NoError(t, s.Commit())
			events.ClearDispatchedEvents()

			bucketID := b.target
			if tc.done {
				bucketID = moveDoneBucket
			}
			mustBulkMove(t, s, tc.ids, bucketID, 0)
			require.NoError(t, s.Commit())
			assert.Equal(t, tc.want, dispatchedMoveTaskIDs(s))

			for _, e := range events.GetDispatchedEvents((&TaskUpdatedEvent{}).Name()) {
				ev := e.(*TaskUpdatedEvent)
				assert.Equal(t, int64(1), ev.Doer.ID)
				assert.Equal(t, storedMoveTask(t, s, ev.Task.ID).Done, ev.Task.Done)
				assert.NotEmpty(t, ev.Task.Title)
			}
		})
	}
}

func TestBulkTask_BucketMove_Selector(t *testing.T) {
	u := &user.User{ID: 1}
	selectorMove := func(bucketID, after int64, filter string) *BulkTaskUpdate {
		bt := newBucketMove(nil, bucketID, after)
		bt.Selector = &BulkTaskSelector{
			ProjectID:     1,
			ProjectViewID: 1,
			Filter:        filter,
		}
		return bt
	}

	t.Run("the resolved order is the resulting order", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)

		bt := selectorMove(b.target, 27, "id in 9, 11, 31")
		require.NoError(t, runBulkMove(s, u, bt))
		require.NoError(t, s.Commit())
		require.ElementsMatch(t, []int64{9, 11, 31}, bt.TaskIDs)
		want := append([]int64{27}, bt.TaskIDs...)
		assertMoveOrder(t, s, b.target, append(want, 29, 30)...)
	})

	t.Run("after_task_id selected as well", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)

		err := runBulkMove(s, u, selectorMove(b.target, 27, "id in 9, 27"))
		require.True(t, IsErrInvalidData(err), "got %T: %v", err, err)
		assertMoveOrder(t, s, b.target, 27, 29, 30)
	})

	t.Run("more tasks than task_ids takes", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := newMoveBoard(t, s)

		tasks := make([]*Task, 0, 300)
		for i := range cap(tasks) {
			tasks = append(tasks, &Task{
				Title:       "selected",
				ProjectID:   1,
				Index:       int64(1000 + i),
				CreatedByID: 1,
			})
		}
		_, err := s.Insert(tasks)
		require.NoError(t, err)

		bt := selectorMove(b.target, 29, "")
		bt.Selector.Search = "selected"
		require.NoError(t, runBulkMove(s, u, bt))
		require.NoError(t, s.Commit())
		require.Len(t, bt.TaskIDs, 300)
		want := append([]int64{27, 29}, bt.TaskIDs...)
		assertMoveOrder(t, s, b.target, append(want, 30)...)
	})
}
