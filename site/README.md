# Bricks-DS marketing site

A static page: HTML, CSS and JavaScript, with no build step and no dependencies.

```bash
python3 -m http.server -d site 8000
```

Then open http://localhost:8000.

- `index.html`: page content.
- `styles.css`: layout and type. The terminal previews use the color values in `pkg/tokens`.
- `hero.js`: animated text art in the hero.
- `app.js`: browser previews of the components. They imitate the terminal rendering and do not run the Go code.
- `assets/demo.gif`: copy of `docs/demo.gif`.
- `assets/fonts/`: Jost and JetBrains Mono, under the SIL Open Font License.

The hero art is text drawn by `hero.js`. It holds still for visitors who prefer reduced motion and has a pause button.

## Deploying

`.github/workflows/pages.yml` publishes this folder to GitHub Pages when a change to it reaches `main`. In the repository settings, set Pages to use GitHub Actions as its source.
