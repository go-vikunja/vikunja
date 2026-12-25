---
name: brain-dump
description: Turn a free-form list of things the user needs to do or has done into Vikunja changes, matching each item to existing tasks before offering to create new ones. Use when the user dumps notes, a to-do list, meeting outcomes or status updates and wants them reflected in Vikunja.
---

# Brain dump

Read `references/conventions.md` first.

## Split

Break the user's text into separate items. One item is one thing to do or one piece of news about a thing. For each item, note:

- what it is about, in a few keywords
- what the user wants: new work, progress on existing work, finished work, or a changed date or priority
- any dates ("by Friday"), people, projects or labels the user mentioned

Do not ask clarifying questions yet.

## Match

1. Call `user_show` with `fields: ["username", "settings"]` for the timezone and `default_project_id`.
2. Call `projects_list` and `labels_list` once, so you can resolve names to IDs.
3. For each item, call `tasks_list` with `q` set to its most distinctive keyword and `filter: "done = false"`, asking only for `id`, `title`, `project_id` and `due_date`. Try a second keyword if nothing fits. Search done tasks only when the item reports something finished.
4. Decide per item: a confident match, several candidates, or no match.

## Propose

Show one numbered table with an entry per item: the user's words, the matched task (or "new"), and the action.

- Finished: mark the task done.
- Progress or news: add a comment, and update the description, due date or priority if the user asked.
- No match: create a task with a clear title, the project the user named (or their default project), and any date or label they mentioned.
- Several candidates: list them and ask which one is meant.

Ask about everything that is unclear in this single message.

## Apply

After the user confirms:

- `tasks_update` for done flags, dates, priorities and descriptions
- `task_comments_create` for progress notes
- `tasks_create` for new tasks

Then list what changed, with links.
