# Flow

AI-native agentic ERP. HR & payroll, accounting & finance.

## Local run (no keys needed)

Local Postgres is used for development. Neon, Resend, and Trigger.dev
are wired in Phase G for production.

```bash
cp .env.example .env   # then set DATABASE_URL to your local Postgres
npm install
npm run migrate        # applies SQL migrations
npm run dev:api        # Go API on :8080
npm run dev:web        # Next.js on :3000
```

## Production

- Set `DATABASE_URL`, `DATABASE_URL_UNPOOLED` to Neon.
- Set `RESEND_API_KEY` and `TRIGGER_SECRET_KEY`.
- Build with `apps/api/Dockerfile`. Deploy web to Vercel.

See `FLOW.md` (product/architecture), `PLAN.md`, and `TODO.md` (A–G gates).
