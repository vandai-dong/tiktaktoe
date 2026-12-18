const $ = (selector) => document.querySelector(selector);
const board = $("#board");
const setupModal = $("#setup-modal");
const resultModal = $("#result-modal");
const statsKey = "tic-tac-glow-session-stats";
let game = null;
let countedGame = null;
let computerTimer = null;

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
  const response = await fetch(path, { headers: { "Content-Type": "application/json" }, ...options });
  const body = await response.json();
  if (!response.ok) throw new Error(body.error || "Something went wrong. Try again.");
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
    cell.disabled = Boolean(mark) || game.status === "complete" || game.turn !== game.playerMark;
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
  $("#result-title").textContent = resultHeading();
  $("#result-eyebrow").textContent = game.winner === game.playerMark ? "Spotlight moment" : "Match complete";
  $("#result-copy").textContent = game.winner === game.playerMark ? "That was a gorgeous line. Keep the streak going?" : game.winner === "draw" ? "Perfectly matched. Want to break the tie?" : "A rematch is the best kind of comeback.";
  $("#result-icon").textContent = game.winner === game.playerMark ? "★" : game.winner === "draw" ? "↔" : "✦";
  if (!resultModal.open) resultModal.showModal();
}

async function startGame(event) {
  event.preventDefault();
  const form = new FormData($("#setup-form"));
  const difficulty = form.get("difficulty");
  try {
    game = await request("/api/games", { method: "POST", body: JSON.stringify({ size: Number(form.get("size")), playerMark: form.get("mark"), first: form.get("first"), difficulty }) });
    game.difficulty = difficulty;
    clearTimeout(computerTimer);
    countedGame = null;
    setupModal.close();
    renderGame();
  } catch (error) { $("#hint").textContent = error.message; }
}

async function playMove(row, col) {
  try {
    game = await request("/api/games/" + game.id + "/moves", { method: "POST", body: JSON.stringify({ row, col }) });
    renderGame();
    if (game.status === "playing" && game.turn === game.computerMark) {
      scheduleComputerMove(game.id);
    }
  } catch (error) { $("#hint").textContent = error.message; }
}

function scheduleComputerMove(gameID) {
  clearTimeout(computerTimer);
  computerTimer = setTimeout(async () => {
    if (!game || game.id !== gameID || game.status !== "playing" || game.turn !== game.computerMark) return;
    try {
      game = await request("/api/games/" + game.id + "/computer-move", { method: "POST", body: "{}" });
      renderGame();
    } catch (error) { $("#hint").textContent = error.message; }
  }, 3000);
}

async function rematch() {
  try {
    const difficulty = game.difficulty;
    clearTimeout(computerTimer);
    game = await request("/api/games/" + game.id + "/restart", { method: "POST", body: "{}" });
    game.difficulty = difficulty;
    resultModal.close();
    countedGame = null;
    renderGame();
  } catch (error) { $("#hint").textContent = error.message; }
}

$("#setup-form").addEventListener("submit", startGame);
$("#new-game-button").addEventListener("click", () => { clearTimeout(computerTimer); setupModal.showModal(); });
$("#change-settings").addEventListener("click", () => { resultModal.close(); setupModal.showModal(); });
$("#rematch-button").addEventListener("click", rematch);
$("#reset-stats").addEventListener("click", () => { stats = { ...defaultStats }; saveStats(); });
renderStats();
setupModal.showModal();
