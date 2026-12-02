"use strict";

const byId = (id) => document.getElementById(id);
const money = new Intl.NumberFormat("ru-RU", {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});
const axisNumber = new Intl.NumberFormat("ru-RU", { maximumFractionDigits: 2 });

async function submitExperiment(input, button, version) {
  const error = byId("error");
  error.hidden = true;
  button.disabled = true;
  try {
    const headers = { "Content-Type": "application/json" };
    if (version) headers["X-Model-Version"] = version;
    const response = await fetch("/api/experiments", {
      method: "POST",
      headers,
      body: JSON.stringify(input),
    });
    const data = await response.json();
    if (!response.ok) throw new Error(data.error.message);
    location.assign(data.report_url);
  } catch (e) {
    error.textContent =
      e instanceof TypeError
        ? "Сервер недоступен. Повторите попытку."
        : e.message;
    error.hidden = false;
    button.disabled = false;
  }
}

function setupForm(form) {
  const scenario = byId("scenario");
  const updateMarket = () => {
    const shift = scenario.value === "shift";
    byId("phase1").textContent = shift ? "До смены" : "Все показы";
    byId("phase2").hidden = !shift;
  };
  scenario.addEventListener("change", updateMarket);
  updateMarket();
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    submitExperiment(
      {
        scenario: scenario.value,
        steps: byId("steps").valueAsNumber,
        epsilon: byId("epsilon").valueAsNumber,
        seed: byId("seed").valueAsNumber,
      },
      form.querySelector("button"),
    );
  });
}

function tickInterval(span) {
  const base = 10 ** Math.floor(Math.log10(span / 4));
  return [1, 2, 2.5, 5, 10].find((f) => f * base >= span / 4) * base;
}

function plot(report) {
  const canvas = byId("chart"),
    ctx = canvas.getContext("2d"),
    tip = byId("tooltip");
  const series = [
    {
      name: "Чередование",
      curve: report.strategies.alternating.mean_curve,
      color: "#006954",
      dash: [],
    },
    {
      name: "ε-greedy",
      curve: report.strategies.epsilon_greedy.mean_curve,
      color: "#bd462a",
      dash: [7, 3],
    },
  ];
  const min = Math.min(0, ...series[0].curve, ...series[1].curve),
    max = Math.max(0, ...series[0].curve, ...series[1].curve);
  const interval = tickInterval(Math.max(max - min, 1));
  const lo = Math.floor(min / interval) * interval,
    hi = Math.max(lo + interval, Math.ceil(max / interval) * interval);
  let selected = null;
  let left = 0,
    right = 0;
  function paint() {
    const w = canvas.clientWidth,
      h = canvas.clientHeight,
      ratio = window.devicePixelRatio || 1;
    if (!w || !h) return;
    canvas.width = Math.round(w * ratio);
    canvas.height = Math.round(h * ratio);
    ctx.scale(ratio, ratio);
    left = w < 450 ? 62 : 76;
    right = w - 20;
    const top = 25,
      bottom = h - 46;
    const x = (i) => left + (i / (report.steps - 1)) * (right - left);
    const y = (v) => bottom - ((v - lo) / (hi - lo)) * (bottom - top);
    const line = (x1, y1, x2, y2, color, dash = []) => {
      ctx.beginPath();
      ctx.setLineDash(dash);
      ctx.strokeStyle = color;
      ctx.lineWidth = 1;
      ctx.moveTo(x1, y1);
      ctx.lineTo(x2, y2);
      ctx.stroke();
      ctx.setLineDash([]);
    };
    ctx.font = "11px system-ui";
    ctx.fillStyle = "#526567";
    ctx.textAlign = "right";
    for (let v = lo; v <= hi + interval * 0.001; v += interval) {
      line(left, y(v), right, y(v), v === 0 ? "#9aa9a1" : "#dce1d7");
      ctx.fillText(axisNumber.format(v), left - 7, y(v) + 4);
    }
    ctx.save();
    ctx.translate(12, (top + bottom) / 2);
    ctx.rotate(-Math.PI / 2);
    ctx.textAlign = "center";
    ctx.fillText("Накопленная прибыль", 0, 0);
    ctx.restore();
    ctx.textAlign = "center";
    const count = Math.min(report.steps, w < 450 ? 4 : 6);
    for (let j = 0; j < count; j++) {
      const i = Math.round((j * (report.steps - 1)) / (count - 1));
      ctx.fillText(String(i + 1), x(i), bottom + 16);
    }
    ctx.fillText("Показы", (left + right) / 2, h - 5);
    if (report.change_step !== null) {
      const px = x(report.change_step - 1);
      line(px, top, px, bottom, "#77846d", [3, 4]);
      ctx.textAlign = px > right - 75 ? "right" : "left";
      ctx.fillText("Смена · " + report.change_step, px, top - 6);
    }
    for (const s of series) {
      ctx.beginPath();
      ctx.strokeStyle = s.color;
      ctx.lineWidth = 2.3;
      ctx.setLineDash(s.dash);
      s.curve.forEach((value, i) => {
        if (i === 0) ctx.moveTo(x(i), y(value));
        else ctx.lineTo(x(i), y(value));
      });
      ctx.stroke();
      ctx.setLineDash([]);
    }
    if (selected === null) {
      tip.hidden = true;
      return;
    }
    line(x(selected), top, x(selected), bottom, "#60716d", [2, 3]);
    for (const s of series) {
      ctx.beginPath();
      ctx.fillStyle = s.color;
      ctx.arc(x(selected), y(s.curve[selected]), 3.5, 0, Math.PI * 2);
      ctx.fill();
    }
    tip.textContent = [
      "Показ " + (selected + 1),
      ...series.map((s) => s.name + "  " + money.format(s.curve[selected])),
    ].join("\n");
    tip.hidden = false;
    tip.style.left =
      Math.max(0, Math.min(w - tip.offsetWidth, x(selected) + 10)) + "px";
    tip.style.top = "26px";
  }
  canvas.tabIndex = 0;
  canvas.addEventListener("pointermove", (e) => {
    selected = Math.max(
      0,
      Math.min(
        report.steps - 1,
        Math.round(
          ((e.clientX - canvas.getBoundingClientRect().left - left) /
            (right - left)) *
            (report.steps - 1),
        ),
      ),
    );
    paint();
  });
  const clear = () => {
    selected = null;
    paint();
  };
  canvas.addEventListener("pointerleave", clear);
  canvas.addEventListener("blur", clear);
  canvas.addEventListener("keydown", (e) => {
    if (!["ArrowLeft", "ArrowRight"].includes(e.key)) return;
    e.preventDefault();
    selected =
      selected === null
        ? 0
        : Math.min(
            report.steps - 1,
            Math.max(0, selected + (e.key === "ArrowRight" ? 1 : -1)),
          );
    paint();
  });
  new ResizeObserver(paint).observe(canvas);
  paint();
}

if (byId("form")) setupForm(byId("form"));
if (byId("report")) {
  const report = JSON.parse(byId("report").textContent);
  document
    .querySelectorAll("[data-num]")
    .forEach(
      (cell) => (cell.textContent = money.format(Number(cell.dataset.num))),
    );
  byId("repeat")?.addEventListener("click", (event) => {
    const { scenario, steps, epsilon, seed } = report;
    submitExperiment(
      { scenario, steps, epsilon, seed },
      event.currentTarget,
      report.model_version,
    );
  });
  plot(report);
}
