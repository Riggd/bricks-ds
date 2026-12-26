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
- `assets/demo.gif`: copy of `docs/demo.gif` with the demo program.
- `assets/compose.png`: screenshot of `examples/compose`.
- `assets/demo-done.png`: the finished demo, shown in place of the GIF for reduced motion.
- `assets/fonts/`: Jost and JetBrains Mono, under the SIL Open Font License.

The hero art is text drawn by `hero.js`. It holds still for visitors who prefer reduced motion and has a pause button.

## Deploying

The portfolio site's Netlify build (`Riggd/portfolio`) copies this folder from `main` to `/projects/bricks-ds/`. Keep every link to a local file relative, so the page works under that path.
