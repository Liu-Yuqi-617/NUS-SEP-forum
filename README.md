# NUS SEP Connect

NUS SEP Connect is a web forum where National University of Singapore students can find and share Student Exchange Programme (SEP) advice. Discussions are organised into topics such as application, course mapping, accommodation, and school life. Posts can be filtered by NUS faculty or school and partner university.

Developed by **Liu Yuqi** for the CVWO AY26/27 Winter Assignment, *Gossip with Go*.

## Features

- Register and log in with a username and password.
- Persist the signed-in interface across page reloads using JWT authentication.
- Browse topics, posts, and comments without logging in.
- Create community topics and edit or delete only topics you own.
- Protect predefined system topics from modification.
- Prevent deletion of topics that contain posts.
- Create, edit, and delete your own posts and comments.
- Filter posts by a controlled list of NUS faculties or schools.
- Filter posts using partner-university tags derived from existing posts.
- Enforce authentication and ownership rules in the backend.

## Technology Stack

| Layer | Technology |
| --- | --- |
| Frontend | React, TypeScript, Vite, Material UI |
| Backend | Go, Gin |
| Database | PostgreSQL, GORM |
| Authentication | bcrypt, JWT |
| Testing | Go `testing`, `httptest`, in-memory repository |

The frontend communicates with the backend through RESTful JSON APIs. HTTP handlers depend on a shared Store interface: the running application uses PostgreSQL, while unit tests use an in-memory implementation.

## Repository Structure

```text
NUS-SEP-forum/
├── backend/
│   ├── cmd/server/          # Application entry point
│   └── internal/
│       ├── api/             # Gin router and handlers
│       ├── auth/            # Password hashing and JWT service
│       ├── database/        # PostgreSQL connection, migration, and seeding
│       ├── model/           # Domain and GORM models
│       └── store/           # Store interface and repository implementations
├── frontend/
│   └── src/                 # React application and API client
└── README.md
```

## Database Schema

```mermaid
erDiagram
    USERS ||--o{ TOPICS : creates
    USERS ||--o{ POSTS : writes
    USERS ||--o{ COMMENTS : writes
    TOPICS ||--o{ POSTS : contains
    POSTS ||--o{ COMMENTS : contains

    USERS {
        bigint id PK
        varchar username UK
        varchar password_hash
        timestamptz created_at
        timestamptz updated_at
    }

    TOPICS {
        bigint id PK
        varchar name UK
        text description
        bigint created_by FK
        boolean is_system
        timestamptz created_at
        timestamptz updated_at
    }

    POSTS {
        bigint id PK
        bigint topic_id FK
        bigint user_id FK
        varchar title
        text content
        varchar faculty
        varchar partner_university
        timestamptz created_at
        timestamptz updated_at
    }

    COMMENTS {
        bigint id PK
        bigint post_id FK
        bigint user_id FK
        text content
        timestamptz created_at
        timestamptz updated_at
    }
```

`topics.created_by` and `posts.partner_university` are nullable. System topics have no creator. Usernames and topic names are case-insensitively unique. Deleting a post cascades to its comments, while a topic containing posts cannot be deleted.

## Local Setup

### Prerequisites

Install the following tools:

- Go
- Node.js LTS and npm
- PostgreSQL
- Git

Confirm that they are available:

```powershell
go version
node --version
npm --version
psql --version
```

### 1. Clone the Repository

```powershell
git clone https://github.com/Liu-Yuqi-617/NUS-SEP-forum.git
cd NUS-SEP-forum
```

### 2. Create the PostgreSQL Database

Open PostgreSQL using an existing administrative account:

```powershell
psql -U postgres
```

Create a database user and database. Replace the example password with a secure local password:

```sql
CREATE USER nus_sep_user WITH PASSWORD 'replace_with_a_secure_password';
CREATE DATABASE nus_sep_forum OWNER nus_sep_user;
\q
```

### 3. Configure the Backend

Copy the example environment file:

```powershell
Copy-Item backend\.env.example backend\.env
```

Edit `backend/.env` and replace the example database password and JWT secret. The file must remain local and must not be committed.

Install backend dependencies:

```powershell
cd backend
go mod download
```

Start the backend:

```powershell
go run ./cmd/server
```

On startup, GORM creates or updates the four database tables and inserts the protected system topics. The API runs at `http://localhost:8080`.

Verify the service and database connection:

```text
http://localhost:8080/health
http://localhost:8080/health/db
```

### 4. Configure the Frontend

Open another terminal:

```powershell
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies `/api` and `/health` requests to the backend on port 8080.

## Environment Variables

| Variable | Required | Description |
| --- | --- | --- |
| `PORT` | No | Backend port; defaults to `8080` |
| `DATABASE_URL` | Yes | PostgreSQL connection string used by GORM |
| `JWT_SECRET` | Yes | Secret used to sign and validate JWTs |

Do not commit `backend/.env`. Commit only `backend/.env.example` with placeholder values.

## Authorisation Rules

- Visitors may read topics, posts, and comments.
- Authenticated users may create community topics, posts, and comments.
- Users may edit or delete only resources they own.
- System topics cannot be modified or deleted.
- Community topics can be deleted only by their creator and only when empty.
- The backend performs every authentication and ownership check.

## API Overview

| Method | Route | Authentication |
| --- | --- | --- |
| `POST` | `/api/auth/register` | Public |
| `POST` | `/api/auth/login` | Public |
| `GET` | `/api/topics` | Public |
| `POST` | `/api/topics` | Required |
| `PATCH`, `DELETE` | `/api/topics/:topicID` | Owner only |
| `GET`, `POST` | `/api/topics/:topicID/posts` | POST requires authentication |
| `GET`, `PATCH`, `DELETE` | `/api/posts/:postID` | Writes require ownership |
| `GET`, `POST` | `/api/posts/:postID/comments` | POST requires authentication |
| `PATCH`, `DELETE` | `/api/comments/:commentID` | Owner only |

Protected requests use:

```http
Authorization: Bearer <token>
```

## Testing and Checks

Run backend tests:

```powershell
cd backend
go test ./...
```

Run frontend linting and a production build:

```powershell
cd frontend
npm run lint
npm run build
```

## Planned Extensions

- Free-text search across post titles and content.
- Upvotes for useful posts and guides.
- Optional privacy-conscious offer verification using a Vision LLM.

## AI Usage Declaration

OpenAI Codex was used during this project for planning, code generation, debugging, code review, test suggestions, UI refinement, and documentation drafting. All generated suggestions were reviewed, adapted to the project requirements, and validated through tests, linting, production builds, and manual inspection. The submitted architecture, implementation decisions, and code remain the responsibility of the author.
