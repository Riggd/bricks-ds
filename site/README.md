# Bricks-DS marketing site

A static page: HTML, CSS and JavaScript, with no build step and no dependencies.

```bash
python3 -m http.server -d site 8000
```

Then open http://localhost:8000.

- `index.html`: page content.
- `styles.css`: layout and type. The terminal previews use the color values in `pkg/tokens`.
- `app.js`: browser previews of the components. They imitate the terminal rendering and do not run the Go code.
- `assets/demo.gif`: copy of `docs/demo.gif`.
- `assets/fonts/`: Jost and JetBrains Mono, under the SIL Open Font License.

The composition in the hero is original artwork drawn for this project.

The site is not deployed.
