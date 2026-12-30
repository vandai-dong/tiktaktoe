const $ = (selector) => document.querySelector(selector);
const board = $("#board");
const setupModal = $("#setup-modal");
const resultModal = $("#result-modal");
const statsKey = "tic-tac-glow-session-stats";
let game = null;
let countedGame = null;
let computerTimer = null;
let pending = null;
let starting = false;
let needsSync = false;

const defaultStats = { wins: 0, losses: 0, draws: 0, streak: 0 };
let stats = { ...defaultStats, ...readStats() };

function readStats() {
  try { return JSON.parse(sessionStorage.getItem(statsKey)) || {}; } catch { return {}; }
}
function saveStats() {
  sessionStorage.setItem(statsKey, JSON.stringify(stats));
  renderStats();
}
function renderStats() {
  $("#wins").textContent = stats.wins;
  $("#losses").textContent = stats.losses;
  $("#draws").textContent = stats.draws;
  $("#streak").textContent = stats.streak;
}

async function request(path, options = {}) {
  const response = await fetch(path, { signal: AbortSignal.timeout(15000), headers: { "Content-Type": "application/json" }, ...options });
  const body = await response.json();
  if (!response.ok) {
    const error = new Error(body.error || "Something went wrong. Try again.");
    error.status = response.status;
    throw error;
  }
  return body;
}

function renderGame() {
  if (!game) return;
  board.innerHTML = "";
  board.style.gridTemplateColumns = "repeat(" + game.size + ", 1fr)";
  game.board.forEach((row, rowIndex) => row.forEach((mark, colIndex) => {
    const cell = document.createElement("button");
    cell.type = "button";
    cell.className = "cell " + (mark ? mark.toLowerCase() : "");
    cell.textContent = mark;
    cell.setAttribute("aria-label", mark ? "Row " + (rowIndex + 1) + ", column " + (colIndex + 1) + ": " + mark : "Row " + (rowIndex + 1) + ", column " + (colIndex + 1) + ": empty");
    cell.disabled = Boolean(pending) || needsSync || Boolean(mark) || game.status === "complete" || game.turn !== game.playerMark;
    cell.addEventListener("click", () => playMove(rowIndex, colIndex));
    board.append(cell);
  }));

  const playerTurn = game.turn === game.playerMark;
  const indicator = $("#turn-indicator");
  indicator.textContent = game.status === "complete" ? "✦" : game.turn;
  indicator.className = "turn-indicator " + (!playerTurn && game.status !== "complete" ? "computer" : "");
  indicator.setAttribute("aria-label", game.status === "complete" ? "Match complete" : (playerTurn ? "Your" : "Computer") + " turn");
  $("#match-label").textContent = game.size + " × " + game.size + " · you are " + game.playerMark + " · " + (game.difficulty || "hard") + " mode";
  $("#status").textContent = game.status === "complete" ? resultHeading() : playerTurn ? "Your move." : "Computer thinking…";
  $("#hint").textContent = game.status === "complete" ? "Ready for another round?" : playerTurn ? "Pick an open square." : "The computer is choosing a square…";

  if (game.status === "complete") finishMatch();
}

function resultHeading() {
  if (game.winner === "draw") return "It’s a draw.";
  return game.winner === game.playerMark ? "You win!" : "Computer wins.";
}

function finishMatch() {
  if (countedGame !== game.id) {
    countedGame = game.id;
    if (game.winner === game.playerMark) { stats.wins += 1; stats.streak += 1; }
    else if (game.winner === "draw") { stats.draws += 1; stats.streak = 0; }
    else { stats.losses += 1; stats.streak = 0; }
    saveStats();
  }
  if (setupModal.open) return;
  $("#result-title").textContent = resultHeading();
  $("#result-eyebrow").textContent = game.winner === game.playerMark ? "Spotlight moment" : "Match complete";
  $("#result-copy").textContent = game.winner === game.playerMark ? "That was a gorgeous line. Keep the streak going?" : game.winner === "draw" ? "Perfectly matched. Want to break the tie?" : "A rematch is the best kind of comeback.";
  $("#result-icon").textContent = game.winner === game.playerMark ? "★" : game.winner === "draw" ? "↔" : "✦";
  if (!resultModal.open) resultModal.showModal();
}

function showError(selector, message = "") {
  const target = $(selector);
  target.hidden = !message;
  target.textContent = message;
}

function post(path, data = {}) {
  return request(path, { method: "POST", body: JSON.stringify(data) });
}

async function startGame(event) {
  event.preventDefault();
  if (starting) return;
  starting = true;
  $("#start").disabled = true;
  showError("#setup-error");
  const form = new FormData($("#setup-form"));
  try {
    const next = await post("/api/games", {
      size: Number(form.get("size")), playerMark: form.get("mark"),
      first: form.get("first"), difficulty: form.get("difficulty"),
    });
    game = next;
    pending = null;
    $("#rematch-button").disabled = false;
    needsSync = false;
    countedGame = null;
    $("#retry").hidden = true;
    showError("#result-error");
    setupModal.close();
    renderGame();
  } catch (error) {
    showError("#setup-error", error.message);
  } finally {
    starting = false;
    $("#start").disabled = false;
  }
}

function computerTurn() {
  return game?.status === "playing" && game.turn === game.computerMark;
}

function scheduleComputerMove() {
  clearTimeout(computerTimer);
  if (!computerTurn() || setupModal.open || pending || needsSync) return;
  const current = game;
  computerTimer = setTimeout(() => {
    if (game === current && !setupModal.open) return action("computer-move");
  }, 3000);
}

function playMove(row, col) {
  if (game?.status !== "playing" || game.turn !== game.playerMark || game.board[row][col]) return;
  return action("moves", { row, col });
}

// A lost response may follow a committed move. Read the board before
// accepting more input, and discard results superseded by a new game.
async function action(name, data) {
  if (pending || setupModal.open || (needsSync && name !== "sync")) return;
  clearTimeout(computerTimer);
  const token = {};
  pending = token;
  const path = "/api/games/" + game.id;
  $("#retry").hidden = true;
  $("#rematch-button").disabled = true;
  showError("#result-error");
  for (const cell of board.children) cell.disabled = true;
  let message = "";
  let next;
  try {
    if (name !== "sync") {
      try {
        next = await post(path + "/" + name, data);
      } catch (error) {
        if (pending !== token) return;
        message = error.message;
      }
    }
    if (!next) next = await request(path);
    if (pending !== token) return;
    if (next.turn !== game.turn || next.status !== game.status) message = "";
    if (game.status === "complete" && next.status === "playing") {
      countedGame = null;
      resultModal.close();
    }
    game = next;
    needsSync = false;
  } catch (error) {
    if (pending !== token) return;
    if (error.status === 404) {
      // The server has discarded this game. Keep the final board disabled.
      game = null;
      needsSync = false;
      resultModal.close();
      $("#turn-indicator").textContent = "–";
      $("#turn-indicator").setAttribute("aria-label", "Game unavailable");
      $("#status").textContent = "Game unavailable.";
      message = "Start a new game to continue.";
    } else {
      needsSync = true;
      message = error.message + " Retry or start a new game.";
    }
  } finally {
    if (pending === token) {
      pending = null;
      $("#rematch-button").disabled = false;
      renderGame();
      if (message) {
        $("#hint").textContent = message;
        if (resultModal.open) showError("#result-error", message);
      }
      $("#retry").hidden = !needsSync && !(message && computerTurn());
      if ($("#retry").hidden) scheduleComputerMove();
    }
  }
}

function openSetup() {
  clearTimeout(computerTimer);
  showError("#setup-error");
  setupModal.showModal();
}

$("#setup-form").addEventListener("submit", startGame);
$("#new-game-button").addEventListener("click", openSetup);
$("#change-settings").addEventListener("click", () => { resultModal.close(); openSetup(); });
setupModal.addEventListener("cancel", event => {
  if (starting) event.preventDefault();
});
setupModal.addEventListener("close", () => {
  if (setupModal.open) return;
  if (game?.status === "complete") finishMatch();
  else if ($("#retry").hidden) scheduleComputerMove();
});
$("#retry").addEventListener("click", () => action(needsSync ? "sync" : "computer-move"));
$("#rematch-button").addEventListener("click", () => action(needsSync ? "sync" : "restart"));
$("#reset-stats").addEventListener("click", () => { stats = { ...defaultStats }; saveStats(); });
renderStats();
setupModal.showModal();
