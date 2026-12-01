# Working with Vikunja

## Tools

Tools not in your tool list are called through `do_action`; `find_action` returns their input schemas. Call `filter_syntax` before writing a non-trivial filter.

## Data model

- A task's `priority` is 0 (unset), 1 low, 2 medium, 3 high, 4 urgent, 5 do now.
- `done` is a flag; `done_at` records when it was set.
- Kanban views have buckets. If a view has a `done_bucket_id`, moving a task there marks it done and marking it done moves it there.
- `due_date`, `start_date` and `end_date` are RFC 3339 timestamps. An unset date comes back as `0001-01-01T00:00:00Z`; send `null` to clear one.
- Labels and projects are referenced by numeric ID in filters, not by title.

## Dates

Read the user's `settings.timezone` first and pass it as `filter_timezone` on every task list call, so `now/d` means midnight where the user is. Write dates with the user's UTC offset. `settings.week_start` gives the first day of their week (0 is Sunday).

## Changing things

1. Collect everything, then show the user one numbered list of proposed changes, grouped by kind.
2. Change nothing until the user confirms. Accept partial confirmations ("all but 3").
3. Apply the same change to many tasks with one `tasks_bulk_update` call (`task_ids`, `fields`, `values`); it is all-or-nothing.
4. Report what changed, with task titles and links in the form `/tasks/<id>`.

Never delete tasks or projects in these workflows. Offer to mark a task done instead, with a comment saying why.
