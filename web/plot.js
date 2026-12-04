const graph = document.querySelector("#graph-view");
const viewLinks = document.querySelectorAll(".view-switcher a");
const plotForm = document.querySelector("#plot-form");
const plotSubmit = plotForm.querySelector("[type=submit]");
const plotExamples = document.querySelector("#plot-examples");
const extraExamples = document.querySelector("#extra-plot-examples");
const plotError = document.querySelector("#plot-error");
const canvas = document.querySelector("#plot-canvas");
const slider = document.querySelector("#plot-slider");
const coordinate = document.querySelector("#plot-coordinate");
const sampleRows = document.querySelector("#plot-samples");
const sampleNote = document.querySelector("#sample-note");
const context = canvas.getContext("2d");

let points = [];
let selected = 100;

function switchView() {
  const isGraph = location.hash === "#graph";
  graph.hidden = !isGraph;
  document.querySelector("#calculator-view").hidden = isGraph;
  viewLinks.forEach((link) => {
    if ((link.hash === "#graph") === isGraph) {
      link.setAttribute("aria-current", "true");
    } else {
      link.removeAttribute("aria-current");
    }
  });
  if (isGraph && points.length === 0 && !plotSubmit.disabled) plotForm.requestSubmit();
}

function formatValue(value, digits = 6) {
  if (value === null) return "정의되지 않음";
  const magnitude = Math.abs(value);
  if (magnitude > 0 && (magnitude < 0.001 || magnitude >= 1e6)) return value.toExponential(3);
  return Number(value.toPrecision(digits)).toString();
}

function chartBounds(width, height) {
  return { left: width < 440 ? 58 : 68, right: width - 15, top: 18, bottom: height - 36 };
}

function valueScale() {
  const values = points.flatMap(({ y }) => y === null ? [] : [y]);
  const magnitude = Math.max(1e-300, ...values.map(Math.abs));
  const normalized = values.map((value) => value / magnitude);
  const low = Math.min(...normalized);
  const high = Math.max(...normalized);
  const padding = (high - low) * .08 || .1;
  return { magnitude, min: low - padding, max: high + padding };
}

function strokeLine(x1, y1, x2, y2, color) {
  context.beginPath();
  context.strokeStyle = color;
  context.moveTo(x1, y1);
  context.lineTo(x2, y2);
  context.stroke();
}

function drawChart() {
  const { width, height } = canvas.getBoundingClientRect();
  if (!width || !height) return;
  const ratio = window.devicePixelRatio || 1;
  const pixelWidth = Math.round(width * ratio);
  const pixelHeight = Math.round(height * ratio);
  if (canvas.width !== pixelWidth || canvas.height !== pixelHeight) {
    canvas.width = pixelWidth;
    canvas.height = pixelHeight;
  }
  context.setTransform(ratio, 0, 0, ratio, 0, 0);
  context.clearRect(0, 0, width, height);
  context.lineWidth = 1;
  if (!points.length) return;

  const { left, right, top, bottom } = chartBounds(width, height);
  const { magnitude, min, max } = valueScale();
  const xStart = points[0].x;
  const xEnd = points.at(-1).x;
  const px = (index) => left + index * (right - left) / (points.length - 1);
  const py = (normalized) => bottom - (normalized - min) * (bottom - top) / (max - min);

  context.font = "11px monospace";
  context.fillStyle = "#a8b7ab";
  for (let i = 0; i <= 5; i += 1) {
    const normalized = min + (max - min) * i / 5;
    const y = py(normalized);
    const value = normalized * magnitude;
    strokeLine(left, y, right, y, "#28372b");
    context.textAlign = "right";
    if (Number.isFinite(value)) context.fillText(formatValue(value, 4), left - 6, y + 4);
  }
  const ticks = width < 440 ? 2 : 6;
  for (let i = 0; i <= ticks; i += 1) {
    const fraction = i / ticks;
    const x = left + (right - left) * fraction;
    strokeLine(x, top, x, bottom, "#28372b");
    context.textAlign = i === 0 ? "left" : i === ticks ? "right" : "center";
    context.fillText(formatValue(xStart * (1 - fraction) + xEnd * fraction, 4), x, bottom + 19);
  }
  if (min <= 0 && max >= 0) strokeLine(left, py(0), right, py(0), "#546a57");
  if (xStart <= 0 && xEnd >= 0) {
    const zero = left + (-xStart / (xEnd - xStart)) * (right - left);
    strokeLine(zero, top, zero, bottom, "#546a57");
  }

  context.beginPath();
  context.strokeStyle = "#c4ef9b";
  context.lineWidth = 2;
  let connected = false;
  points.forEach(({ y }, index) => {
    if (y === null) {
      connected = false;
    } else {
      const yPixel = py(y / magnitude);
      if (connected) context.lineTo(px(index), yPixel);
      else context.moveTo(px(index), yPixel);
      connected = true;
    }
  });
  context.stroke();
  context.beginPath();
  context.fillStyle = "#c4ef9b";
  points.forEach(({ y }, index) => {
    if (y !== null && points[index - 1]?.y == null && points[index + 1]?.y == null) {
      const yPixel = py(y / magnitude);
      context.moveTo(px(index) + 2, yPixel);
      context.arc(px(index), yPixel, 2, 0, 2 * Math.PI);
    }
  });
  context.fill();

  const { y } = points[selected];
  context.lineWidth = 1;
  strokeLine(px(selected), top, px(selected), bottom, "#88a583");
  if (y !== null) {
    context.beginPath();
    context.arc(px(selected), py(y / magnitude), 4.5, 0, 2 * Math.PI);
    context.fillStyle = "#def9bc";
    context.fill();
  }
}

function selectSample(index) {
  selected = index;
  slider.value = index;
  const { x, y } = points[index];
  const summary = "x = " + formatValue(x) + " · f(x) = " + formatValue(y);
  coordinate.textContent = summary;
  slider.setAttribute("aria-valuetext", summary);
  const start = Math.max(0, Math.min(index - 2, points.length - 5));
  const rows = points.slice(start, start + 5).map((point, offset) => {
    const row = document.createElement("tr");
    if (start + offset === selected) row.className = "active";
    for (const value of [point.x, point.y]) {
      row.insertCell().textContent = formatValue(value);
    }
    return row;
  });
  sampleRows.replaceChildren(...rows);
  drawChart();
}

function selectFromPointer(event) {
  if (!points.length) return;
  const rect = canvas.getBoundingClientRect();
  const { left, right } = chartBounds(rect.width, rect.height);
  const position = (event.clientX - rect.left - left) / (right - left);
  const index = Math.round(Math.max(0, Math.min(1, position)) * (points.length - 1));
  if (index !== selected) selectSample(index);
}

canvas.addEventListener("pointerdown", selectFromPointer);
canvas.addEventListener("pointermove", (event) => {
  if (event.pointerType === "mouse") selectFromPointer(event);
});
slider.addEventListener("input", () => selectSample(Number(slider.value)));
new ResizeObserver(drawChart).observe(canvas);

function applyPreset(control) {
  const { expression, min, max, mode } = control.dataset;
  plotForm.elements.expression.value = expression;
  plotForm.elements.min.value = min;
  plotForm.elements.max.value = max;
  plotForm.elements.mode.value = mode;
  plotForm.requestSubmit();
}

plotExamples.addEventListener("click", (event) => {
  const preset = event.target.closest("button[data-preset]");
  if (preset && !plotSubmit.disabled) applyPreset(preset);
});

extraExamples.addEventListener("change", () => {
  const preset = extraExamples.selectedOptions[0];
  extraExamples.value = "";
  if (preset?.dataset.preset && !plotSubmit.disabled) applyPreset(preset);
});

plotForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (plotSubmit.disabled) return;
  const { expression, mode, min, max } = plotForm.elements;
  const angleMode = mode.value;
  plotSubmit.disabled = true;
  plotExamples.disabled = true;
  plotError.hidden = true;
  try {
    const response = await fetch("/plot", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        expression: expression.value, mode: angleMode,
        min: min.valueAsNumber, max: max.valueAsNumber,
      }),
    });
    const result = await response.json();
    if (!response.ok) {
      plotError.textContent = result.error;
      plotError.hidden = false;
      return;
    }
    points = result.points;
    slider.disabled = false;
    slider.max = points.length - 1;
    sampleNote.hidden = true;
    document.querySelector("#chart-title").textContent = "그래프 · " + angleMode.toUpperCase();
    selectSample(Math.floor(points.length / 2));
  } catch {
    plotError.textContent = "계산 서버에 연결할 수 없습니다.";
    plotError.hidden = false;
  } finally {
    plotSubmit.disabled = false;
    plotExamples.disabled = false;
  }
});

window.addEventListener("hashchange", switchView);
switchView();
