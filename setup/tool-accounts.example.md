# Tool accounts

Use the account that fits the task. Being listed here doesn't grant permission to publish contact details or change external systems.

This file says which account to use and where its login lives. It never holds a password, key or token. Every row below is made up, so replace them with your own and save the file as `tool-accounts.md`, outside any public repo.

## Trusted machines

| Machine | What it holds |
| --- | --- |
| Laptop (`my-laptop`) | The browser with your logins, and the password manager app. |
| Build machine (`my-builder`) | No browser logins. CLIs sign in with tokens from the password manager. |

## CLIs

| Tool | Default account or profile | How to pick it |
| --- | --- | --- |
| GitHub CLI | `your-login` | Use `client-login` for the client's repos, and switch back after. |
| AWS CLI | Profile `work` | Always pass `--profile`. |
| Stripe CLI | Sandbox only | Never sign in to live mode here. |

## Web consoles

| Service | Signed-in account | Role and notes |
| --- | --- | --- |
| Google Cloud | you@example.com | Owner of the `example-prod` project. |
| Sentry | team@example.com | Error tracking for every product. |

## Billing

| Vendor | Billing account | Where to read the bill |
| --- | --- | --- |
| OpenRouter | team@example.com | API, with the key named "OpenRouter billing" in the password manager. |

## Test accounts

| Account | Email | Login lives in | Notes |
| --- | --- | --- | --- |
| Standing test user | test+user@example.com | Password manager, item "Test user" | Safe for production checks. Never give it real data. |

## Identities

Which address to send from, and when.

| Identity | Email | Use for |
| --- | --- | --- |
| Work | you@example.com | Clients and vendors. |
| Personal | me@example.com | Nothing, unless asked. |
