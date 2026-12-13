# NUS SEP Connect

NUS SEP Connect is a web forum for National University of Singapore students who are researching, preparing for, or returning from the Student Exchange Programme (SEP). It brings university-specific advice on module mapping, accommodation, visas, living costs, and student life into one structured and searchable community.

This repository is being developed for the CVWO AY26/27 Winter Assignment, **Gossip with Go**.

## The problem

Useful SEP knowledge is currently scattered across general Reddit threads, short-lived Telegram chats, and static spreadsheets. Students often struggle to find advice for a particular partner university or understand the background of the person sharing it.

NUS SEP Connect organises discussions by information category, with faculty and partner university metadata attached to individual posts:

```text
Topic (for example, Course Mapping)
└── Post [Faculty] [Partner University]
    └── Comment
```

This keeps broad categories consistent while allowing students to filter posts for combinations such as `Course Mapping + SOC + UC Berkeley`.

## MVP scope

The first release focuses on a reliable, easy-to-understand forum that satisfies the core assignment requirements.

### Authentication

- Register with a unique username and password.
- Log in and log out.
- Keep the authenticated session across page reloads.
- Store only salted password hashes; never store or log plain-text passwords.

### Topics and forum browsing

- Let visitors and authenticated users browse topics, posts, and comments.
- Seed the application with `Application`, `Pre-departure Preparation`, `Course Mapping`, `Accommodation`, `School Life`, `Visa`, and `Other` as protected system topics.
- Let authenticated users create community topics when the predefined categories are insufficient.
- Let topic creators edit their own community topics.
- Let topic creators delete their own community topics only while those topics contain no posts, preventing the accidental deletion of content written by other users.
- Prevent every user from editing or deleting protected system topics.
- Treat topic names as case-insensitively unique to avoid duplicates such as `Scholarships` and `scholarships`.
- Let visitors and authenticated users read posts and comments.

### Content management

- Let authenticated users create posts under a topic and comment on posts.
- Let authors edit or delete only their own posts and comments.
- Enforce authorisation in the Go backend, not only in the user interface.
- Store a post's NUS faculty and optional partner university as structured fields for filtering.

### Topic authorisation rules

NUS SEP Connect does not require an administrator role for the MVP. Topic ownership and the `is_system` flag determine authorisation.

| Operation | Rule |
| --- | --- |
| Create | Any authenticated user may create a community topic. The backend assigns `created_by` from the authenticated user and always sets `is_system` to `false`. |
| Read | Anyone may list topics, view a topic, and read its posts. |
| Update | Only the creator may update a community topic. System topics cannot be updated. |
| Delete | Only the creator may delete a community topic, and only when it has no posts. System topics cannot be deleted. |

Failed ownership checks return `403 Forbidden`. Attempts to delete a non-empty topic return `409 Conflict`. Duplicate topic names also return `409 Conflict`.

The frontend shows edit and delete controls only to the creator of a community topic, but the backend remains the source of truth for every permission decision.

### Post filtering

Posts can be filtered within a topic using `faculty` and `partner_university` query parameters. For example:

```http
GET /api/topics/3/posts?faculty=SOC&partner_university=UC%20Berkeley
```

`faculty` is selected from a controlled list in the user interface to avoid inconsistent values such as `SOC`, `SoC`, and `School of Computing`. `partner_university` is optional because some advice applies to SEP generally rather than to one host university.

## Planned extensions

These features are intentionally outside the core MVP and will be considered only after the forum has been implemented, tested, and deployed:

- Additional post tags and more advanced search filters.
- Upvotes for useful posts and guides.
- Filtering by verified-author status.
- Optional privacy-first host university verification from a redacted offer screenshot, with the uploaded image discarded after processing.

## Technology stack

| Layer | Technology | Purpose |
| --- | --- | --- |
| Frontend | React, TypeScript, Vite | Responsive single-page user interface with typed API payloads |
| UI | Material UI | Reusable navigation, card, form, dialog, and status components |
| Backend | Go, Gin | RESTful JSON API and server-side authorisation |
| Data access | GORM | Relational persistence behind repository interfaces |
| Database | PostgreSQL | Referential integrity and consistent local/production behaviour |
| Authentication | bcrypt, JWT | Password hashing and authenticated API requests |

The frontend and backend are decoupled and communicate through RESTful JSON APIs. The planned backend structure separates HTTP handlers, business services, repositories, and middleware so that responsibilities remain explicit and testable.

## Core data model

- `users`: `id`, `username`, `password_hash`, `created_at`, `updated_at`
- `topics`: `id`, `name`, `description`, `created_by` (nullable), `is_system`, `created_at`, `updated_at`
- `posts`: `id`, `topic_id`, `user_id`, `title`, `content`, `faculty`, `partner_university` (nullable), `created_at`, `updated_at`
- `comments`: `id`, `post_id`, `user_id`, `content`, `created_at`, `updated_at`

A user can create many community topics, posts, and comments. A topic has many posts, and a post has many comments. System topics have a null `created_by`; community topics reference their creator. Deleting a post cascades to its comments, while deleting a non-empty topic is rejected instead of cascading to posts owned by other users.

The main relationships are:

```text
users  1 ─── N topics
users  1 ─── N posts
users  1 ─── N comments
topics 1 ─── N posts
posts  1 ─── N comments
```

Foreign-key and filter columns are indexed. Topic names use a unique index on `LOWER(name)` so uniqueness is enforced case-insensitively.

## Repository structure

```text
NUS-SEP-forum/
├── backend/          # Go + Gin API
├── frontend/         # React + Vite + TypeScript client
└── README.md
```

The application source code and local setup instructions will be added as each layer is initialised.

## MVP completion criteria

The MVP is complete when a user can register, log in, browse the predefined topics, filter posts by faculty and partner university, create a community topic, create a post, comment on a post, and modify only content they own. System-topic protection, ownership checks, non-empty-topic deletion protection, and the complete workflow must be verified by backend tests and a deployed end-to-end flow.

## Current status

The MVP now includes a Gin REST API, JWT authentication, PostgreSQL persistence through GORM, system-topic seeding, ownership enforcement, and a basic React client. The interface is intentionally minimal while the core end-to-end workflow is being validated.
