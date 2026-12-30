const { test } = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");

function fixture() {
  const elements = new Map();
  function element() {
    const listeners = {};
    return {
      style: {}, children: [], open: false,
      set innerHTML(value) { this.children = []; },
      setAttribute() {},
      append(child) { this.children.push(child); },
      addEventListener(event, fn) { listeners[event] = fn; },
      fire(event = "click") { return listeners[event]?.({ preventDefault() {} }); },
      showModal() { this.open = true; },
      close() { this.open = false; this.fire("close"); },
    };
  }
  function get(id) {
    if (!elements.has(id)) elements.set(id, element());
    return elements.get(id);
  }
  const timers = new Map();
  const calls = [];
  const replies = [];
  vm.runInNewContext(fs.readFileSync("static/app.js", "utf8"), {
    AbortSignal,
    document: { querySelector: get, createElement: element },
    sessionStorage: { getItem() {}, setItem() {} },
    FormData: class {
      get(key) { return { size: "3", mark: "X", first: "player", difficulty: "hard" }[key]; }
    },
    setTimeout(fn, ms) { timers.set(fn, ms); return fn; },
    clearTimeout(fn) { timers.delete(fn); },
    async fetch(path) {
      calls.push(path);
      const body = await replies.shift();
      if (!body) throw new Error("offline");
      if (body.status === 404) return { ok: false, status: 404, json: async () => body };
      return { ok: true, json: async () => body };
    },
  });
  return {
    get, calls, replies, timers,
    start: () => get("#setup-form").fire("submit"),
    move: () => get("#board").children[0].fire(),
    async tick() {
      assert.equal(timers.size, 1);
      const [[fn, delay]] = timers;
      assert.equal(delay, 3000);
      timers.delete(fn);
      await fn();
    },
  };
}

function state(turn = "X", id = "a") {
  return { id, turn, playerMark: "X", computerMark: "O", status: "playing",
    size: 3, difficulty: "hard", board: Array.from({ length: 3 }, () => ["", "", ""]) };
}

test("closing setup restores exactly one pending turn", async () => {
  const ui = fixture();
  ui.replies.push(state(), state("O"), state());
  await ui.start();
  await ui.move();
  ui.get("#new-game-button").fire();
  assert.equal(ui.timers.size, 0);
  ui.get("#setup-modal").close();
  await ui.tick();
  assert.equal(ui.calls.at(-1), "/api/games/a/computer-move");
  assert.equal(ui.get("#status").textContent, "Your move.");
});

test("rapid clicks submit only one move", async () => {
  const ui = fixture();
  ui.replies.push(state(), state("O"));
  await ui.start();
  await Promise.all([ui.move(), ui.move()]);
  assert.equal(ui.calls.length, 2);
});

test("a late response cannot replace a new match", async () => {
  const ui = fixture();
  let resolve;
  ui.replies.push(state(), new Promise(r => { resolve = r; }), state("X", "b"), state("O", "b"));
  await ui.start();
  const pending = ui.move();
  ui.get("#new-game-button").fire();
  await ui.start();
  resolve(state("O"));
  await pending;
  await ui.move();
  assert.equal(ui.calls.at(-1), "/api/games/b/moves");
});

test("a lost move response is reconciled without resubmission", async () => {
  const ui = fixture();
  ui.replies.push(state(), null, state("O"), state());
  await ui.start();
  await ui.move();
  assert.deepEqual(ui.calls, ["/api/games", "/api/games/a/moves", "/api/games/a"]);
  await ui.tick();
  assert.equal(ui.get("#status").textContent, "Your move.");
});

test("offline recovery retries the read before enabling moves", async () => {
  const ui = fixture();
  ui.replies.push(state(), null, null, state());
  await ui.start();
  await ui.move();
  assert.equal(ui.get("#retry").hidden, false);
  assert.ok(ui.get("#board").children.every(cell => cell.disabled));
  await ui.get("#retry").fire();
  assert.equal(ui.calls.at(-1), "/api/games/a");
  assert.equal(ui.get("#board").children[0].disabled, false);
});

test("computer request failure allows an explicit retry", async () => {
  const ui = fixture();
  ui.replies.push(state(), state("O"), null, state("O"), state());
  await ui.start();
  await ui.move();
  await ui.tick();
  assert.equal(ui.get("#retry").hidden, false);
  await ui.get("#retry").fire();
  assert.equal(ui.get("#status").textContent, "Your move.");
});

test("reopening results does not count a win twice", async () => {
  const ui = fixture();
  ui.replies.push(state(), { ...state(), status: "complete", winner: "X" }, state());
  await ui.start();
  await ui.move();
  ui.get("#change-settings").fire();
  ui.get("#setup-modal").close();
  assert.equal(ui.get("#wins").textContent, 1);
  await ui.get("#rematch-button").fire();
  assert.equal(ui.get("#result-modal").open, false);
});

test("a result received during setup counts even if a new game starts", async () => {
  const ui = fixture();
  ui.replies.push(state(), { ...state(), status: "complete", winner: "X" }, state("X", "b"));
  await ui.start();
  const move = ui.move();
  ui.get("#new-game-button").fire();
  await move;
  assert.equal(ui.get("#result-modal").open, false);
  await ui.start();
  assert.equal(ui.get("#wins").textContent, 1);
});

test("an expired computer turn cannot be retried or rescheduled", async () => {
  const ui = fixture();
  ui.replies.push(state(), state("O"), null, { status: 404, error: "game not found" });
  await ui.start();
  await ui.move();
  await ui.tick();
  assert.equal(ui.get("#retry").hidden, true);
  assert.match(ui.get("#status").textContent, /unavailable/i);
  ui.get("#new-game-button").fire();
  ui.get("#setup-modal").close();
  assert.equal(ui.timers.size, 0);
  ui.get("#new-game-button").fire();
  ui.replies.push(state("X", "b"));
  await ui.start();
  assert.equal(ui.get("#board").children[0].disabled, false);
});
