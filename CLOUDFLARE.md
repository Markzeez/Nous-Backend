# Cloudflare API deployment

The Worker in `worker/index.ts` forwards requests to the Go API container built
from `Dockerfile`. Cloudflare Containers require a Workers Paid plan and Docker
for image builds.

## Local development

1. Copy `.dev.vars.example` to `.dev.vars` and set `MONGO_URI` and `JWT_SECRET`.
2. Set `FRONTEND_URL` to the exact origin of the frontend.
3. Run `npm install`, then `npm run dev`.

The Go API applies CORS using `FRONTEND_URL`, including preflight `OPTIONS`
requests. Keep this value as a single origin (scheme, host, and optional port),
not a URL path.

## Deploy

Set the required Worker secrets:

```powershell
npx wrangler secret put MONGO_URI
npx wrangler secret put JWT_SECRET
```

Set `FRONTEND_URL` as a Worker variable to the deployed frontend's exact origin.
Set `SMTP_PASS` as a Worker secret if SMTP email delivery is configured. Then
deploy from this directory with `npm run deploy`.
