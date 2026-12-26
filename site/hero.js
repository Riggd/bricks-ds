// Animated text art for the hero: colored bricks fall and stack into the
// letters DS, a staggered wall and a stepped pyramid, then drop away.
(() => {
  "use strict";

  const art = document.getElementById("hero-art");
  const button = document.getElementById("hero-pause");

  const COLS = 56; // matches the font size of .ascii pre
  const ROWS = 28;
  const FRAME_MS = 80;

  const FLOOR = ROWS - 1;
  const BRICK = 6; // a brick is 6 columns by 2 rows
  const SLOT = BRICK + 1; // plus the gap to the next one
  const GAP = 2; // frames between two drops
  const HOLD = 32; // frames a finished build stays up
  const GRAVITY = 1; // rows per frame, per frame

  // Course 0 sits on the floor.
  const courseRow = (course) => FLOOR - 2 * (course + 1);
  const brick = (col, course, color) => ({ col, course, row: courseRow(course), color });

  // The letters DS, one character per brick, top course first.
  const letters = () => {
    const glyphs = [
      ["rr.", "r.r", "r.r", "r.r", "rr."],
      ["yyy", "y..", "yyy", "..y", "yyy"],
    ];
    const left = Math.floor((COLS - (7 * SLOT - 1)) / 2);
    const out = [];
    // Each line of a letter is two courses tall.
    for (let course = 0; course < 10; course++) {
      glyphs.forEach((glyph, g) => {
        [...glyph[4 - Math.floor(course / 2)]].forEach((color, i) => {
          if (color !== ".") out.push(brick(left + (g * 4 + i) * SLOT, course, color));
        });
      });
    }
    return out;
  };

  const wall = () => {
    const out = [];
    for (let course = 0; course < 9; course++) {
      for (let col = -(course % 2) * 3; col < COLS; col += SLOT) {
        out.push(brick(col, course, "rwryb"[out.length % 5]));
      }
    }
    return out;
  };

  const pyramid = () => {
    const out = [];
    for (let course = 0; course < 7; course++) {
      const count = 7 - course;
      const left = Math.floor((COLS - (count * SLOT - 1)) / 2);
      for (let i = 0; i < count; i++) out.push(brick(left + i * SLOT, course, "brywbry"[course]));
    }
    return out;
  };

  // Frames until a brick dropped from the top reaches the given row.
  const fallTime = (row) => Math.ceil(Math.sqrt((2 * (row + 2)) / GRAVITY));

  const scenes = [letters(), wall(), pyramid()].map((bricks) => {
    bricks.forEach((b, i) => {
      b.drop = i * GAP;
      b.land = b.drop + fallTime(b.row);
    });
    const built = Math.max(...bricks.map((b) => b.land));
    const clear = built + HOLD;
    const top = Math.max(...bricks.map((b) => b.course));
    // The floor gives way from the bottom course up, two frames apart.
    return { bricks, built, clear, length: clear + top * 2 + 12 };
  });

  const draw = (scene, frame) => {
    const chars = Array.from({ length: ROWS }, () => Array(COLS).fill(" "));
    const colors = Array.from({ length: ROWS }, () => Array(COLS).fill("d"));
    const put = (row, col, char, color) => {
      if (row < 0 || row >= ROWS || col < 0 || col >= COLS) return;
      chars[row][col] = char;
      colors[row][col] = color;
    };

    for (let row = 0; row < ROWS; row += 4) {
      for (let col = 0; col < COLS; col += 7) put(row, col, ".", "d");
    }
    for (let col = 0; col < COLS; col++) put(FLOOR, col, "=", "w");

    scene.bricks.forEach((b) => {
      const age = frame - b.drop;
      if (age < 0) return;
      let top = Math.min(b.row, Math.round(-2 + (GRAVITY / 2) * age * age));
      const leaving = frame - scene.clear - b.course * 2;
      if (leaving > 0) top = b.row + Math.round((GRAVITY / 2) * leaving * leaving);

      for (let i = 0; i < BRICK; i++) {
        const end = i === 0 ? "[" : i === BRICK - 1 ? "]" : "";
        // Bricks disappear once they pass the floor.
        if (top < FLOOR) put(top, b.col + i, end || "=", b.color);
        if (top + 1 < FLOOR) put(top + 1, b.col + i, end || "_", b.color);
      }

      // A puff of dust beside a brick that has just landed.
      const since = frame - b.land;
      if (since >= 0 && since < 3) {
        for (const col of [b.col - 1 - since, b.col + BRICK + since]) {
          if (chars[b.row + 1][col] === " ") put(b.row + 1, col, since ? "." : "*", "w");
        }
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
  let scene = 0;
  let frame = 24;
  let timer = null;
  let paused = false;
  let visible = true;

  const step = () => {
    if (++frame >= scenes[scene].length) {
      frame = 0;
      scene = (scene + 1) % scenes.length;
    }
    draw(scenes[scene], frame);
  };

  // Runs the animation only while it is wanted and on screen.
  const sync = () => {
    clearInterval(timer);
    timer = null;
    button.hidden = motion.matches;
    // Reduced motion shows the finished letters.
    if (motion.matches) draw(scenes[0], scenes[0].built + 3);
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

  draw(scenes[scene], frame);
  sync();
})();
