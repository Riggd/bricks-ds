// Browser previews of the Bricks-DS components. They imitate the terminal
// rendering in pkg/components; they do not run the Go code.
(() => {
  "use strict";

  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const demo = (name) => document.querySelector(`[data-demo="${name}"]`);
  const theme = () => document.body.dataset.theme || "dark";

  const span = (cls, text) => {
    const el = document.createElement("span");
    if (cls) el.className = cls;
    el.textContent = text;
    return el;
  };
  const line = (...parts) => {
    const el = document.createElement("div");
    el.append(...parts);
    return el;
  };
  const clamp = (n, max) => Math.max(0, Math.min(n, max));

  // Input select
  const selectEl = demo("select");
  const options = ["Run tests", "Build artifacts", "Deploy to production"];
  const select = { at: 0, result: "" };

  const renderSelect = () => {
    const rows = options.map((option, i) => {
      const on = i === select.at;
      const row = line(on ? "> " : "  ", span(on ? "primary" : "text", option));
      row.className = "row";
      row.addEventListener("click", () => {
        select.at = i;
        select.result = option;
        renderSelect();
      });
      return row;
    });
    selectEl.replaceChildren(line(span("primary", "What do you want to do?")), ...rows);
    if (select.result) {
      selectEl.append(line(" "), line("You selected: ", span("success", select.result)));
    }
  };

  selectEl.addEventListener("keydown", (event) => {
    const step = { ArrowUp: -1, k: -1, ArrowDown: 1, j: 1 }[event.key];
    if (step) select.at = clamp(select.at + step, options.length - 1);
    else if (event.key === "Home") select.at = 0;
    else if (event.key === "End") select.at = options.length - 1;
    else if (event.key !== "Enter") return;
    select.result = event.key === "Enter" ? options[select.at] : "";
    event.preventDefault();
    renderSelect();
  });

  // Confirm
  const confirmEl = demo("confirm");
  const confirmState = { yes: false, result: null };

  const renderConfirm = () => {
    const choice = (label, on, value) => {
      const el = span("hit", "");
      el.append(on ? "> " : "  ", span(on ? "primary" : "secondary", label));
      el.addEventListener("click", () => {
        confirmState.yes = value;
        confirmState.result = value;
        renderConfirm();
      });
      return el;
    };
    const row = line(
      choice("Deploy", confirmState.yes, true),
      "  ",
      choice("Abort", !confirmState.yes, false),
    );
    row.className = "row";
    confirmEl.replaceChildren(line(span("primary", "Deploy changes to production?")), row);
    if (confirmState.result !== null) {
      const ok = confirmState.result;
      confirmEl.append(
        line(" "),
        line(ok ? "Confirmed: " : "Declined: ", span(ok ? "success" : "warning", ok ? "Deploying to production" : "Deployment aborted")),
      );
    }
  };

  confirmEl.addEventListener("keydown", (event) => {
    const key = event.key;
    let submit = null;
    if (key === "ArrowLeft" || key === "h") confirmState.yes = true;
    else if (key === "ArrowRight" || key === "l") confirmState.yes = false;
    // Tab toggles, as in the terminal. Shift+Tab still moves focus away.
    else if (key === "Tab" && !event.shiftKey) confirmState.yes = !confirmState.yes;
    else if (key === "y" || key === "Y") submit = confirmState.yes = true;
    else if (key === "n" || key === "N") submit = confirmState.yes = false;
    else if (key === "Enter") submit = confirmState.yes;
    else return;
    confirmState.result = submit;
    event.preventDefault();
    renderConfirm();
  });

  // Text input
  const textEl = demo("text");
  const input = textEl.querySelector("input");
  const errorEl = textEl.querySelector("[data-error]");
  const resultEl = textEl.querySelector("[data-result]");

  input.addEventListener("input", () => {
    errorEl.textContent = "";
    resultEl.replaceChildren();
  });
  input.addEventListener("keydown", (event) => {
    if (event.key !== "Enter") return;
    const value = input.value;
    const valid = value.trim() !== "";
    errorEl.textContent = valid ? "" : "project name cannot be empty";
    resultEl.replaceChildren(...(valid ? ["Project name: ", span("success", value)] : []));
  });

  // Spinner
  const spinnerEl = demo("spinner");
  const variants = {
    dots: { frames: "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏", ms: 100 },
    line: { frames: "-\\|/", ms: 100 },
    minidots: { frames: "⠋⠙⠚⠞⠖⠦⠴⠲⠳⠓", ms: 83 },
    pulse: { frames: "█▓▒░", ms: 125 },
  };
  const frame = span("accent spin-frame", "");
  spinnerEl.append(line(frame, " Building artifacts..."));
  let spinTimer;

  const startSpinner = (name) => {
    const { frames, ms } = variants[name];
    let i = 0;
    clearInterval(spinTimer);
    frame.textContent = frames[0];
    if (!reduced) {
      spinTimer = setInterval(() => {
        i = (i + 1) % frames.length;
        frame.textContent = frames[i];
      }, ms);
    }
  };

  document.querySelectorAll("[data-variant]").forEach((button) => {
    button.addEventListener("click", () => {
      document.querySelectorAll("[data-variant]").forEach((b) => b.setAttribute("aria-pressed", String(b === button)));
      startSpinner(button.dataset.variant);
    });
  });

  // Progress
  const progressEl = demo("progress");
  const hexToRgb = (hex) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));
  const blend = (from, to, t) => {
    const b = hexToRgb(to);
    return `rgb(${hexToRgb(from).map((v, i) => Math.round(v + (b[i] - v) * t)).join(",")})`;
  };
  let percent = reduced ? 0.6 : 0;

  const bar = (label, solid) => {
    const width = 24;
    const filled = Math.round(width * percent);
    const mono = theme() === "mono";
    const row = line(span("text", label.padEnd(15)));
    const styles = getComputedStyle(progressEl);
    const from = styles.getPropertyValue("--t-primary").trim();
    const to = styles.getPropertyValue("--t-accent").trim();
    // Block characters match the solid and NO_COLOR fills; the gradient uses half blocks.
    const full = solid || mono ? "█" : "▌";
    for (let i = 0; i < filled; i++) {
      const cell = span(solid ? "primary" : "", full);
      if (!solid && !mono) cell.style.color = blend(from, to, i / Math.max(1, filled - 1));
      row.append(cell);
    }
    row.append(span("secondary", "░".repeat(width - filled)));
    row.append(span("secondary", `${String(Math.round(percent * 100)).padStart(4)}%`));
    return row;
  };
  const renderProgress = () => progressEl.replaceChildren(bar("Syncing assets", false), bar("Solid fill", true));

  if (!reduced) {
    let hold = 0;
    setInterval(() => {
      if (percent >= 1) {
        if (++hold < 12) return;
        hold = 0;
        percent = 0;
      } else {
        percent = Math.min(1, percent + 0.04);
      }
      renderProgress();
    }, 140);
  }

  // Table
  const tableEl = demo("table");
  const columns = [["ID", 4], ["Service", 14], ["Region", 12], ["Status", 10]];
  const rows = [
    ["1", "api-gateway", "us-east-1", "healthy"],
    ["2", "auth-worker", "us-west-2", "degraded"],
    ["3", "billing-db", "eu-west-1", "healthy"],
    ["4", "cache-node", "ap-south-1", "offline"],
  ];
  const table = { at: 0, result: null };
  const cells = (values) => values.map((v, i) => ` ${v.padEnd(columns[i][1])} `).join("");

  const renderTable = () => {
    const header = line("  ", span("primary strong", cells(columns.map((c) => c[0]))));
    const rule = line("  ", span("secondary", "─".repeat(cells(columns.map(() => "")).length)));
    const body = rows.map((values, i) => {
      const on = i === table.at;
      const row = line(span(on ? "primary strong" : "text", (on ? "> " : "  ") + cells(values)));
      row.className = "row";
      row.addEventListener("click", () => {
        table.at = i;
        table.result = values;
        renderTable();
      });
      return row;
    });
    tableEl.replaceChildren(header, rule, ...body);
    if (table.result) {
      tableEl.append(line(" "), line("Selected service: ", span("success", table.result[1]), ` (${table.result[3]})`));
    }
  };

  tableEl.addEventListener("keydown", (event) => {
    const step = { ArrowUp: -1, k: -1, ArrowDown: 1, j: 1 }[event.key];
    if (step) table.at = clamp(table.at + step, rows.length - 1);
    else if (event.key !== "Enter") return;
    table.result = event.key === "Enter" ? rows[table.at] : null;
    event.preventDefault();
    renderTable();
  });

  // Theme switcher
  document.querySelectorAll('input[name="theme"]').forEach((radio) => {
    radio.addEventListener("change", () => {
      document.body.dataset.theme = radio.value;
      renderProgress();
    });
  });
  // Browsers can restore the checked radio after a reload.
  document.body.dataset.theme = document.querySelector('input[name="theme"]:checked').value;

  // Copy buttons
  document.querySelectorAll("[data-copy]").forEach((button) => {
    button.addEventListener("click", async () => {
      const source = document.querySelector(button.dataset.copy);
      try {
        await navigator.clipboard.writeText(source.textContent);
        button.textContent = "Copied";
      } catch {
        window.getSelection().selectAllChildren(source);
        button.textContent = "Selected";
      }
      setTimeout(() => (button.textContent = "Copy"), 1600);
    });
  });

  renderSelect();
  renderConfirm();
  startSpinner("dots");
  renderProgress();
  renderTable();
})();
