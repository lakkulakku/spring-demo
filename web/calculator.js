const form = document.querySelector("#calculator");
const expression = document.querySelector("#expression");
const result = document.querySelector("#result");
const equals = form.querySelector("[type=submit]");
const historyList = document.querySelector("#history-list");
const emptyHistory = document.querySelector("#empty-history");
const clearHistory = document.querySelector("#clear-history");
let answer = "";

function showResult(text, isError = false) {
  result.textContent = text;
  result.classList.toggle("error", isError);
}

function clearExpression() {
  expression.value = "";
  expression.focus();
  showResult("0");
}

document.querySelector("#keypads").addEventListener("click", (event) => {
  const key = event.target.closest("button[data-insert], button[data-action]");
  if (!key) return;
  const { action, insert } = key.dataset;
  if (action === "clear") {
    clearExpression();
    return;
  }
  const start = expression.selectionStart;
  const end = expression.selectionEnd;
  if (action === "backspace") {
    expression.setRangeText("", start === end ? Math.max(0, start - 1) : start, end, "end");
  } else if (expression.value.length - (end - start) + insert.length <= expression.maxLength) {
    expression.setRangeText(insert, start, end, "end");
  }
  expression.focus();
});

form.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !event.isComposing) {
    event.preventDefault();
    clearExpression();
  }
});

function addHistory(source, mode, value) {
  const item = document.createElement("li");
  const button = document.createElement("button");
  const label = document.createElement("span");
  const summary = document.createElement("strong");
  button.type = "button";
  button.className = "history-entry";
  label.textContent = mode.toUpperCase() + " · " + source;
  summary.textContent = value;
  button.append(label, summary);
  button.addEventListener("click", () => {
    expression.value = source;
    form.elements.mode.value = mode;
    showResult(value);
    expression.focus();
  });
  item.append(button);
  historyList.prepend(item);
  if (historyList.children.length > 30) historyList.lastElementChild.remove();
  emptyHistory.hidden = true;
  clearHistory.disabled = false;
}

clearHistory.addEventListener("click", () => {
  historyList.replaceChildren();
  emptyHistory.hidden = false;
  clearHistory.disabled = true;
});

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const source = expression.value.trim();
  if (!source || equals.disabled) return;
  const mode = form.elements.mode.value;
  equals.disabled = true;
  try {
    const reply = await fetch("/calculate", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ expression: source, mode, answer }),
    });
    const data = await reply.json();
    if (!reply.ok) {
      showResult(data.error, true);
      return;
    }
    answer = data.answer;
    showResult(data.result);
    addHistory(source, mode, data.result);
  } catch {
    showResult("계산 서버에 연결할 수 없습니다.", true);
  } finally {
    equals.disabled = false;
  }
});
