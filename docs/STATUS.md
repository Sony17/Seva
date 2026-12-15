# Seva Shrinkhla – Status (Milestone 0 audit)

_Audited: 2026-12-15 · Repo: `Sony17/Seva` · 29 commits, last push June 2024_

## TL;DR
A Go REST API skeleton (auth, roles, NGO projects, volunteer hours, events, FAQs, tickets) plus an untouched React boilerplate.
**None of the MVP's core ideas exist yet:** no ledger, no hashing, no payments, no expenses, no bills, no receipts, no NGO verification.
Verdict: **rewrite on the handoff stack (Next.js + Postgres + Prisma)**; keep the old code as reference.

## What's there
| Area | State |
|---|---|
| Backend | Go 1.22 + Echo + GORM + Postgres, `air` hot reload. **Compiles** (`go build ./...` ok). No tests. |
| Auth | Register/login with bcrypt, JWT (HS256, 24h), token blacklist on logout, role middleware |
| Roles | volunteer, donor, ngo, individual, admin |
| Domain | Project (≈ cause, no goal amount), VolunteerHours, Donation (just a number, no gateway), Event, Feedback, SupportTicket, FAQ, Email/SMS notifications (gomail, Twilio), admin dashboard counts |
| Frontend | Create React App boilerplate that calls `/HealthCheck`. Nothing else. |

## What works
- Login / register / role checks end to end (given a DB).
- Basic CRUD for projects, events, FAQs, tickets.

## What's missing vs MVP
- Hash-chained append-only ledger + "Verify ledger" page
- Razorpay / UPI (donations are a fake `POST /donate` with any amount)
- Expenses, bill uploads, bill hashes
- NGO verification (PAN, reg cert, 12A/80G)
- PDF receipts, donor timeline, public cause pages
- Any real frontend

## Security problems (fix/rotate even if we rewrite)
1. **Secrets in git history**: `JWT_SIGNING_KEY`, `SECRET_KEY` and a `DATABASE_URL` were committed (in `seva-backend/cmd/server/.env`, later emptied but still in history). **Rotate them and the DB password.** Treat that DB as compromised.
2. **`POST /register/admin` is public**: anyone can make themselves admin.
3. JWT key is printed to stdout on every login (`internal/utils/jwt.go`); DB connection string is logged at startup (`internal/utils/db.go`).
4. `POST /events` has no auth; `POST /notifications/email` lets any logged-in user send arbitrary email through our SMTP (spam relay).
5. Password "reset" needs the current password (it is really "change password"); no forgot-password flow.
6. Registration returns 500 if the welcome email fails.
7. Compiled binaries (`tmp/main`, ~16 MB each) and `.DS_Store` files are committed.

## Keep / rewrite
| Keep (as reference) | Rewrite |
|---|---|
| Role list and route map (a good spec for permissions) | Everything else, in Next.js App Router + TS + Prisma |
| Model ideas for later: NGO profile, VolunteerHours, FAQ, SupportTicket | Donation, Project→Cause, User (need gateway refs, goal, status, verification) |
| | Auth → Supabase Auth or NextAuth (phone OTP suits Indian donors) |

## Recommended next step
Milestone 1 as a monorepo inside this repo: `/apps/web` (Next.js) + `/packages/trust-ledger`, with the Go code moved to `/legacy` so history is kept.
**Decision for Sony:** rewrite in this repo (recommended) or start a new repo?
