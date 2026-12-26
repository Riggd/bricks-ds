// Animated text art for the hero: a shaded circle, a turning square and
// triangle, and a brick wall that builds itself.
(() => {
  "use strict";

  const art = document.getElementById("hero-art");
  const button = document.getElementById("hero-pause");

  const COLS = 56;
  const ROWS = 28;
  const CW = 0.6; // cell width and height in em, matching .ascii pre
  const CH = 1.15;
  const FRAME_MS = 80;

  // The brick wall fills columns WALL..COLS, five courses of two rows.
  const WALL = 29;
  const DROP_FROM = 14;
  const GAP = 5; // frames between two bricks
  const bricks = [];
  for (let course = 0; course < 5; course++) {
    for (let start = WALL - (course % 2) * 3; start < COLS; start += 7) {
      bricks.push({
        from: Math.max(start, WALL),
        to: Math.min(start + 6, COLS),
        row: 25 - course * 2,
        color: "rwryb"[bricks.length % 5],
      });
    }
  }
  const BUILT = (bricks.length - 1) * GAP + 25 - DROP_FROM;
  const LOOP = BUILT + 36;

  const draw = (frame, time) => {
    const chars = Array.from({ length: ROWS }, () => Array(COLS).fill(" "));
    const colors = Array.from({ length: ROWS }, () => Array(COLS).fill("d"));
    const put = (row, col, char, color) => {
      chars[row][col] = char;
      colors[row][col] = color;
    };

    // Light swinging across the circle, always from the front.
    const light = [Math.cos(time * 0.9) * 0.9, -0.4, 0.5];
    const length = Math.hypot(...light);
    // Square angle and triangle turn.
    const angle = time * 0.45;
    const turn = Math.cos(time * 1.1);
    const half = 7.2 * Math.max(0.35, Math.abs(turn));

    for (let row = 0; row < ROWS; row++) {
      for (let col = 0; col < COLS; col++) {
        const x = (col + 0.5) * CW;
        const y = (row + 0.5) * CH;
        if (row % 4 === 0 && col % 7 === 0) put(row, col, ".", "d");
        if (row === ROWS - 1) put(row, col, "=", "w");

        // Circle, top left.
        const dx = (x - 8.2) / 6.8;
        const dy = (y - 8) / 6.8;
        const rr = dx * dx + dy * dy;
        if (rr <= 1) {
          const lit = (dx * light[0] + dy * light[1] + Math.sqrt(1 - rr) * light[2]) / length;
          put(row, col, ":-=+*#%@"[Math.floor(Math.max(0, Math.min(lit, 0.999)) * 8)], "b");
        }

        // Square, top right.
        const sx = x - 24.8;
        const sy = y - 8;
        const u = sx * Math.cos(angle) + sy * Math.sin(angle);
        const v = sy * Math.cos(angle) - sx * Math.sin(angle);
        const edge = Math.max(Math.abs(u), Math.abs(v));
        if (edge <= 5) put(row, col, edge > 4 ? "@" : "#", "r");

        // Triangle, bottom left.
        if (row >= 16 && row < ROWS - 1) {
          const width = (half * (row - 15)) / (ROWS - 16);
          const off = x - 8.2;
          if (Math.abs(off) <= width) {
            let char = turn >= 0 ? "%" : "+";
            if (row === ROWS - 2) char = "_";
            if (width > 2 * CW && Math.abs(off) > width - CW) char = off < 0 ? "/" : "\\";
            put(row, col, char, "y");
          }
        }
      }
    }

    bricks.forEach((brick, i) => {
      const age = frame - i * GAP;
      if (age < 0) return;
      const top = Math.min(brick.row, DROP_FROM + age);
      for (let col = brick.from; col < brick.to; col++) {
        const end = col === brick.from ? "[" : col === brick.to - 1 ? "]" : "";
        put(top, col, end || "=", brick.color);
        put(top + 1, col, end || "_", brick.color);
      }
    });

    // One span for each run of a color. Every character comes from this file.
    art.innerHTML = chars
      .map((line, row) => {
        let html = "";
        let run = "";
        for (let col = 0; col < COLS; col++) {
          run += line[col];
          if (col === COLS - 1 || colors[row][col + 1] !== colors[row][col]) {
            html += `<span class="${colors[row][col]}">${run}</span>`;
            run = "";
          }
        }
        return html;
      })
      .join("\n");
  };

  const motion = window.matchMedia("(prefers-reduced-motion: reduce)");
  let frame = 45;
  let tick = 0;
  let timer = null;
  let paused = false;
  let visible = true;

  const step = () => {
    frame = (frame + 1) % LOOP;
    tick++;
    draw(frame, (tick * FRAME_MS) / 1000);
  };

  // Runs the animation only while it is wanted and on screen.
  const sync = () => {
    clearInterval(timer);
    timer = null;
    button.hidden = motion.matches;
    if (motion.matches) draw(BUILT, 0.9);
    else if (!paused && visible) timer = setInterval(step, FRAME_MS);
  };

  button.addEventListener("click", () => {
    paused = !paused;
    button.textContent = paused ? "Play" : "Pause";
    sync();
  });
  motion.addEventListener("change", sync);
  new IntersectionObserver((entries) => {
    visible = entries[entries.length - 1].isIntersecting;
    sync();
  }).observe(art);

  draw(frame, 0.9);
  sync();
})();
