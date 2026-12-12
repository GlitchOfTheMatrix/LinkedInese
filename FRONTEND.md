# Frontend for LinkedInese

Build a single-page tool with React, TypeScript, and Vite. A single screen is enough for the three modes. The only application state is the selected mode, the input, the current request, and the latest result or error.

## Screen layout

Put the name **LinkedInese** above a mode control with **Translate**, **Decode**, and **Roast**. Start on Translate. Use a clearly labeled textarea on the left and a result panel on the right. Stack them on narrow screens, with the input and submit button first. A warm neutral background, dark text, and one muted blue accent fit the writing-tool layout. Use a system sans-serif font and preserve line breaks in the output.

| Mode | Input label | Submit button |
| --- | --- | --- |
| Translate | Plain English | Translate |
| Decode | LinkedIn post | Decode |
| Roast | LinkedIn post | Roast |

Show a character counter near the input. Count Unicode code points with `Array.from(text).length` to match the backend’s 4,000-character limit. Disable submission while the input is blank, over the limit, or a request is pending. Keep the submitted text available on errors. Offer a **Copy** button when there’s a result and announce when it succeeds.

Use a labeled radio group for the mode control, visible keyboard focus, and an `aria-live` region for progress and copy feedback. Show network errors next to the submit button. Briefly tell users near the input that submitted text is sent to Groq. Keep drafts in memory unless you intentionally introduce local draft persistence.

## Connect it to the backend

Send `POST /translate` with `Content-Type: application/json` and a body shaped like `{"text":"…","mode":"decode"}`. On success, read `result` and render it as plain text with `white-space: pre-wrap`. Treat generated content as text even when it resembles HTML or Markdown.

| Response | UI behavior |
| --- | --- |
| `200` | Show the result and enable Copy |
| `400`, `413`, `415` | Show the API’s `error` message and preserve the draft |
| `429` | Read `Retry-After` in seconds and show when the user can retry |
| `502`, `503`, `504`, or network error | Show a short availability message and let the user retry manually |

Keep Groq and Redis credentials in the Go service. In development, use a Vite proxy from `/translate` to `http://localhost:8080` so the frontend can always call `fetch('/translate', …)`. In production, serve the built frontend and route `/translate` to Go under the same HTTPS origin. If you host them on different origins, set the backend’s `ALLOWED_ORIGIN` to the frontend origin and expose the backend’s public URL as the frontend API base URL.

Before launch, verify all three modes, multiline copy, keyboard-only operation, a narrow mobile viewport, and the `429` and `503` states against the real API or controlled test responses.
