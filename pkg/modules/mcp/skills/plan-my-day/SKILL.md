---
name: plan-my-day
description: Build a realistic plan for today from overdue, due and high-priority Vikunja tasks, then reschedule what does not fit. Use when the user asks what to work on today, to plan their day, or what is on their plate.
---

# Plan my day

Read `references/conventions.md` first.

## Gather

1. Call `user_show` with `fields: ["username", "settings"]` for the username and timezone.
2. Call `tasks_list` with `filter_timezone` set to that timezone and these filters, one call each:
   - overdue: `done = false && due_date < now/d`
   - due today: `done = false && due_date >= now/d && due_date < now/d+1d`
   - starting today or already running: `done = false && start_date <= now && (end_date >= now/d || end_date = 0001-01-01)`
   - important, undated: `done = false && priority >= 4`, with `filter_include_nulls: false`
   Ask for `fields` such as `id`, `title`, `priority`, `due_date`, `project_id`, `assignees`, `percent_done`, `repeat_after`. Merge the results and drop duplicates.
3. Keep tasks that are unassigned or assigned to the user. Mention, in one line, how many tasks were skipped because they belong to someone else.

## Plan

Ask how much time the user has today, unless they said so already. Then rank:

1. Overdue, by priority then by age.
2. Due today.
3. Priority 4 and 5 without a date.
4. Started or in-progress tasks (`percent_done` above 0).

Propose a plan that fits the time the user gave. A day usually holds three to five meaningful tasks, not twenty. Present:

- **Today**: the ordered list, one line per task, with the reason it made the cut.
- **Not today**: the rest, each with a proposed new due date (tomorrow, a business day later, or next week).

Flag repeating tasks (`repeat_after` above 0): marking them done moves the due date forward instead of closing them.

## Apply

After the user confirms:

- Move every "Not today" task that shares a target date with one `tasks_bulk_update` call using `fields: ["due_date"]`.
- Use `tasks_update` for single changes, such as raising the priority of a task the user picked for today.
