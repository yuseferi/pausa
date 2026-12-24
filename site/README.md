# Ruhzeit landing page

A dependency-free static landing page for Ruhzeit. Plain HTML + CSS (+ a few lines of vanilla JS for the copy buttons) — no build step.

```
site/
├── index.html
├── styles.css
└── assets/
    ├── demo.mp4          # 30s, 1280x720, muted h264 loop
    └── demo-poster.jpg   # first-frame poster
```

## Demo video

The 30-second demo is already wired up in `index.html` and covers: a call
pauses the timer → fullscreen break overlay with Postpone / +5m / +15m / Skip →
local busy-detection preferences. Keep the clip under ~4 MB (`demo.mp4` is
about 2.4 MB) and regenerate the poster from the first frames if you replace it.

## Preview locally

```bash
cd site
python3 -m http.server 8080
# open http://localhost:8080
```

## Deploy

The page deploys automatically to **GitHub Pages** via
`.github/workflows/pages.yml` on every push to `main` that touches `site/`.

One-time setup: **Settings → Pages → Build and deployment → Source =
"GitHub Actions"**.

The site will be available at:

```
https://<owner>.github.io/ruhzeit/
```

To use a custom domain, add a `CNAME` file to this directory containing the
domain, and point a DNS `CNAME` record at `<owner>.github.io`.

## Optional analytics

The app itself is telemetry-free, but you may want privacy-friendly page
analytics. A commented GoatCounter snippet is included at the bottom of
`index.html` — uncomment and set your code if you want it.

## Notes

- Images are referenced from `raw.githubusercontent.com` so the repo stays
  small. If you prefer self-contained assets, copy optimized copies into
  `site/assets/` and update the `src` attributes.
- Once the site is live, add a link to it near the top of the root `README.md`.
