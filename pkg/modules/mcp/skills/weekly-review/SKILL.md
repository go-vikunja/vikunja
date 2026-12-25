---
name: weekly-review
description: Review the past week in Vikunja (what got done, what slipped) and plan the next one by rescheduling or dropping open tasks. Use when the user asks for a weekly review, a retrospective of their week, or to plan next week.
---

# Weekly review

Read `references/conventions.md` first.

## Gather

1. Call `user_show` with `fields: ["username", "settings"]` for the timezone and `week_start`. Use it to decide where "this week" begins.
2. Call `tasks_list` with `filter_timezone` and these filters, one call each:
   - done this week: `done = true && done_at >= now-7d`
   - slipped: `done = false && due_date < now/d`
   - next seven days: `done = false && due_date >= now/d && due_date < now/d+7d`
   - stale: `done = false && updated < now-30d`
   Keep tasks that are unassigned or assigned to the user.

## Review

Write a short summary:

- **Done**: the count, and the highlights grouped by project
- **Slipped**: every overdue task with how long it has been overdue
- **Coming up**: next week's tasks per day; flag days with more than five
- **Gone quiet**: stale tasks that no one has touched

## Plan

For each slipped and stale task, propose one of:

- a new due date next week, spread so no day is overloaded
- drop it: mark it done
- keep it undated

Move only due dates for "coming up" tasks, to balance overloaded days.

## Apply

After the user confirms:

- One `tasks_bulk_update` per target date, with `fields: ["due_date"]`.
- One `tasks_bulk_update` with `fields: ["done"]` for dropped tasks.
- `tasks_update` for anything that needs a different change.
