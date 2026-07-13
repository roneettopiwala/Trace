# Trace

**Find the right people to cold email when applying for a job.**

Trace takes your resume, the company you're applying to, and the job title — then finds relevant recruiters and hiring managers at that company and writes a personalized cold email for each one. You review the drafts and send them yourself.

---

## How it works

1. **Input** — Enter the company name, job title, and upload your resume (PDF)
2. **Find People** — Trace searches for recruiters and hiring managers at that company using [Exa.ai](https://exa.ai), and parses your resume with Claude to extract your background
3. **Draft Emails** — Claude writes a personalized cold email for each person you select, using your actual skills and experience — not a generic template
4. **Send** — Copy each draft and send it from your own inbox

---

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | React, TypeScript, Vite, Tailwind CSS |
| Backend | Go, Gin |
| Contact Discovery | [Exa.ai](https://exa.ai) (LinkedIn search) |
| AI (resume + email) | [Claude API](https://anthropic.com) (claude-sonnet-4-6) |
| Database | PostgreSQL (via [Neon](https://neon.tech)) |
| Frontend Hosting | Vercel |
| Backend Hosting | Railway |

---

## Project Structure

```
Trace/
├── backend/                  # Go API server
│   ├── cmd/server/main.go    # Entry point
│   ├── internal/
│   │   ├── config/           # Environment variable loading
│   │   ├── handlers/         # HTTP request handlers
│   │   │   ├── analyze.go    # POST /api/analyze
│   │   │   └── emails.go     # POST /api/emails/generate
│   │   ├── models/           # Shared data types
│   │   ├── services/
│   │   │   ├── exa_search.go     # Contact discovery via Exa.ai
│   │   │   ├── resume_parser.go  # PDF parsing via Claude
│   │   │   └── email_generator.go # Email drafting via Claude
│   │   └── database/         # PostgreSQL connection
│   └── .env.example
│
└── frontend/                 # React app
    └── src/
        ├── components/
        │   ├── InputStep.tsx      # Step 1: job info + resume upload
        │   ├── ContactsStep.tsx   # Step 2: contact selection
        │   └── EmailsStep.tsx     # Step 3: email drafts
        ├── lib/
        │   └── api.ts             # Backend API calls
        └── types/                 # TypeScript interfaces
```

---

## API Endpoints

### `POST /api/analyze`
Accepts a multipart form with `company`, `job_title`, and a `resume` PDF file.

Runs two things in parallel:
- Parses the resume with Claude → extracts name, school, skills, experience summary
- Searches Exa.ai for recruiters and hiring managers at the company

Returns structured resume data + a list of contacts.

### `POST /api/emails/generate`
Accepts the resume data, selected contacts, job title, and company.

Calls Claude for each contact to generate a personalized cold email using the applicant's actual background.

Returns subject lines and email bodies ready to copy and send.

---

## Running Locally

### Prerequisites
- Go 1.23+
- Node.js 18+
- A PostgreSQL database (free tier on [Neon](https://neon.tech) works)

### 1. Clone the repo

```bash
git clone https://github.com/your-username/trace.git
cd trace
```

### 2. Set up the backend

```bash
cd backend
cp .env.example .env
```

Fill in your `.env`:

```env
DATABASE_URL=postgresql://...
CLAUDE_API_KEY=sk-ant-...
EXA_API_KEY=...
PORT=8080
```

Get your keys:
- **Claude API key** → [console.anthropic.com](https://console.anthropic.com)
- **Exa API key** → [dashboard.exa.ai](https://dashboard.exa.ai)
- **Database URL** → [neon.tech](https://neon.tech) (free)

Run the backend:

```bash
go run ./cmd/server
```

### 3. Set up the frontend

```bash
cd frontend
cp .env.example .env.local
```

Fill in `.env.local`:

```env
VITE_API_URL=http://localhost:8080
```

Run the frontend:

```bash
npm install
npm run dev
```

Open [http://localhost:5173](http://localhost:5173).

---

## Deploying

### Backend → Railway
1. Create a new project at [railway.app](https://railway.app)
2. Connect your GitHub repo, set root directory to `backend`
3. Add the same environment variables from your `.env`
4. Railway auto-detects Go and deploys

### Frontend → Vercel
1. Import your repo at [vercel.com](https://vercel.com)
2. Set root directory to `frontend`
3. Add environment variable:
   ```
   VITE_API_URL=https://your-backend.up.railway.app
   ```
4. Deploy — Vercel auto-detects Vite

---

## Environment Variables

### Backend (`backend/.env`)

| Variable | Description |
|---|---|
| `DATABASE_URL` | PostgreSQL connection string |
| `CLAUDE_API_KEY` | Anthropic API key |
| `EXA_API_KEY` | Exa.ai API key |
| `PORT` | Server port (default: 8080) |

### Frontend (`frontend/.env.local`)

| Variable | Description |
|---|---|
| `VITE_API_URL` | Backend URL (local or deployed) |
