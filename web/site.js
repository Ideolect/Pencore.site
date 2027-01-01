// The map shows the ways in that the demo's own console shows, read from the same place.
"use strict";
const $ = (id) => document.getElementById(id);
const make = (tag, cls, text) => {
  const el = document.createElement(tag);
  if (cls) el.className = cls;
  if (text) el.textContent = text;
  return el;
};
const ways = (n) => `${n} ${n === 1 ? "way" : "ways"}`;

// name turns an id such as "Service/shop/web" or "aws:iam:role/…:role/app-role" into what people call it.
function name(id) {
  if (id === "node:escape") return ["", "The server itself"];
  if (id === "cluster-admin") return ["", "Cluster admin"];
  const last = id.slice(id.lastIndexOf("/") + 1);
  const kinds = [["aws:s3:", "Bucket"], ["aws:iam:role", "Role"], ["aws:iam:user", "User"], ["aws:iam:group", "Group"], ["aws:ec2:sg", "Firewall"],
    ["aws:ec2:instance", "Server"], ["Service/", "Service"], ["Deployment/", "App"], ["ServiceAccount/", "Account"], ["Secret/", "Secret"], ["Data/", "Stored data"]];
  const kind = kinds.find(([start]) => id.startsWith(start));
  return [kind ? kind[1] : "", last];
}

// plan puts every way behind one step: again and again the step that most of the remaining ways share.
function plan(paths) {
  const gates = [];
  let left = paths.filter((p) => p.length > 1);
  while (left.length) {
    const count = new Map();
    for (const p of left) for (const step of p.length > 2 ? p.slice(1, -1) : [`direct ${p[1]}`]) count.set(step, (count.get(step) || 0) + 1);
    const [step, n] = [...count].reduce((best, next) => (next[1] > best[1] ? next : best));
    const through = (p) => (p.length > 2 ? p.slice(1, -1).includes(step) : `direct ${p[1]}` === step);
    gates.push({ step, n, ends: left.filter(through).map((p) => p[p.length - 1]), closed: false });
    left = left.filter((p) => !through(p));
  }
  return gates;
}

const svg = (tag, at) => {
  const el = document.createElementNS("http://www.w3.org/2000/svg", tag);
  for (const k in at) el.setAttribute(k, at[k]);
  return el;
};

// opening says what is open when nothing stands between the internet and the thing itself.
const opening = (id) => (id.startsWith("aws:s3:") ? "Public bucket" : id === "cluster-admin" ? "Admin for anyone" : id === "node:escape" ? "Server open to anyone" : "Open to anyone");

function draw(gates) {
  const host = $("map"), net = make("div", "net"), steps = make("div", "steps"), ends = make("div", "ends"), lines = svg("svg", { "aria-hidden": "true" });
  net.append(make("p", "cap", "Internet"), make("span", "source"));
  steps.append(make("p", "cap", "Steps on the way"));
  ends.append(make("p", "cap", "What they reach"));
  const reach = new Map();
  for (const g of gates) {
    const direct = g.step.startsWith("direct "), [kind, what] = direct ? ["No step between", opening(g.step.slice(7))] : name(g.step);
    g.label = `${what}, ${kind}`;
    g.button = make("button", "step");
    g.button.type = "button";
    g.small = make("small");
    g.kind = g.n > 1 ? `${kind}, ${ways(g.n)}` : kind;
    g.button.append(make("b", "", what), " ", g.small);
    g.button.addEventListener("click", () => { g.closed = !g.closed; show(gates); });
    // Pointing at a step picks its own routes out of the rest.
    const look = (on) => { host.classList.toggle("look", on); for (const l of g.lines) for (const el of [l.into, l.out]) el.classList.toggle("hot", on); };
    for (const e of ["pointerenter", "focus"]) g.button.addEventListener(e, () => look(!g.closed));
    for (const e of ["pointerleave", "blur", "click"]) g.button.addEventListener(e, () => look(false));
    steps.append(g.button);
    g.lines = g.ends.map((end) => {
      if (!reach.has(end)) {
        const [k, n] = name(end), el = make("div", "end"), kind = k || "Full control", small = make("small", "", kind);
        el.append(make("b", "", n), " ", small);
        reach.set(end, { el, small, kind, ways: [] });
      }
      const line = { end, bed: svg("path", { class: "bed" }), into: svg("path", { class: "into", pathLength: "100" }), out: svg("path", { class: "out", pathLength: "100" }), pulse: svg("path", { class: "pulse", pathLength: "100" }) };
      reach.get(end).ways.push(g);
      lines.append(line.bed, line.into, line.out, line.pulse);
      return line;
    });
  }
  ends.append(...[...reach.values()].map((r) => r.el));
  host.replaceChildren(lines, net, steps, ends);
  gates.reach = reach;
  $("meter").replaceChildren(...gates.flatMap((g) => g.ends.map(() => make("i"))));
  // place lays the lines between the boxes wherever the page has put them.
  const place = () => {
    // Offsets, not rectangles: a box that is still sliding in must be measured where it will rest.
    const at = (el) => ({ left: el.offsetLeft + el.offsetParent.offsetLeft, top: el.offsetTop + el.offsetParent.offsetTop, width: el.offsetWidth, height: el.offsetHeight });
    const dot = at(net.querySelector(".source")), x0 = dot.left + dot.width / 2, y0 = dot.top + dot.height / 2, used = new Map();
    lines.setAttribute("viewBox", `0 0 ${host.offsetWidth} ${host.offsetHeight}`);
    const curve = (x1, y1, x2, y2) => `C${(x1 + x2) / 2} ${y1} ${(x1 + x2) / 2} ${y2} ${x2} ${y2}`;
    for (const g of gates) {
      const s = at(g.button), left = s.left, right = s.left + s.width;
      g.lines.forEach((line, i) => {
        const y = s.top + (s.height * (i + 1)) / (g.n + 1), r = reach.get(line.end), e = at(r.el), k = (used.get(line.end) || 0) + 1;
        used.set(line.end, k);
        const x3 = e.left, y3 = e.top + (e.height * k) / (r.ways.length + 1);
        const into = `M${x0} ${y0}${curve(x0, y0, left, y)}`, out = `${curve(right, y, x3, y3)}`;
        line.into.setAttribute("d", into);
        line.out.setAttribute("d", `M${right} ${y}${out}`);
        for (const el of [line.pulse, line.bed]) el.setAttribute("d", `${into}L${right} ${y}${out}`);
      });
    }
  };
  new ResizeObserver(place).observe(host);
  document.fonts.ready.then(place);
  place();
  show(gates);
  arrive(gates, host);
}

const moves = () => window.gsap && matchMedia("(prefers-reduced-motion: no-preference)").matches;
let first, pulses; // the opening scene, and the lights that run along the open ways

// arrive draws the map from the internet inwards. A visitor who acts before the end gets the finished map at once.
function arrive(gates, host) {
  if (!moves()) return;
  const of = (part) => gates.flatMap((g) => g.lines.map((l) => l[part]));
  const end = () => { host.classList.remove("intro"); first = null; run(gates); };
  pulses?.kill();
  host.classList.add("intro");
  first = gsap.timeline({ defaults: { ease: "expo.out", duration: .7 }, onComplete: end })
    .from(host.querySelector(".source"), { scale: 0, ease: "back.out(2.5)" }, 0)
    .from("#meter i", { scaleX: 0, transformOrigin: "left", duration: .4, stagger: .03 }, 0)
    .fromTo(of("into"), { strokeDashoffset: 101 }, { strokeDashoffset: 0, duration: .9, ease: "power2.inOut", stagger: .04, clearProps: "strokeDashoffset" }, .1)
    .from(gates.map((g) => g.button), { opacity: 0, x: -18, stagger: .05, clearProps: "transform,opacity" }, .3)
    .fromTo(of("out"), { strokeDashoffset: 101 }, { strokeDashoffset: 0, duration: .9, ease: "power2.inOut", stagger: .04, clearProps: "strokeDashoffset" }, .7)
    .from([...gates.reach.values()].map((r) => r.el), { opacity: 0, x: -18, stagger: .06, clearProps: "transform,opacity" }, 1.1);
}

// run sends a light along every open way, twice, and then rests.
function run(gates) {
  pulses?.kill();
  const all = gates.flatMap((g) => g.lines.map((l) => l.pulse)), open = gates.filter((g) => !g.closed).flatMap((g) => g.lines.map((l) => l.pulse));
  if (!moves()) return;
  gsap.set(all, { opacity: 0 });
  if (!open.length) return;
  pulses = gsap.timeline({ delay: .3 })
    .set(open, { opacity: 1 })
    .fromTo(open, { strokeDashoffset: 3 }, { strokeDashoffset: -101, duration: 1.7, ease: "power1.inOut", stagger: { amount: .6 }, repeat: 1 })
    .set(open, { opacity: 0 });
}

function show(gates) {
  first?.progress(1);
  for (const g of gates) {
    g.button.setAttribute("aria-pressed", String(g.closed));
    g.small.textContent = g.closed ? (g.n > 1 ? `Closed, ${ways(g.n)} end here` : "Closed") : g.kind;
    for (const l of g.lines) for (const el of [l.into, l.out]) el.classList.toggle("shut", g.closed);
  }
  for (const r of gates.reach.values()) {
    const safe = r.ways.every((g) => g.closed);
    r.el.classList.toggle("safe", safe);
    r.small.textContent = safe ? "No way left" : r.kind;
  }
  const total = gates.reduce((n, g) => n + g.n, 0), shut = gates.filter((g) => g.closed), left = total - shut.reduce((n, g) => n + g.n, 0);
  const done = `${shut.length} ${shut.length === 1 ? "step" : "steps"} closed`;
  $("board-title").textContent = !shut.length ? `${ways(total)} into Sample Bank` : left ? `${ways(left)} left, ${done}` : `No way in left, ${done}`;
  $("board-note").textContent = left ? "Select a step to close it and see which routes end." : "That is the order Pencore gives your team: the biggest step first.";
  $("next").disabled = false;
  $("next").hidden = !left;
  $("won").hidden = left > 0;
  $("next").textContent = shut.length ? "Close the next one" : "Close the biggest step";
  $("reset").hidden = !shut.length;
  // The meter has one mark for each way; the newly closed ones turn one after the other.
  let n = 0;
  [...$("meter").children].forEach((mark, i) => {
    const closed = i < total - left;
    mark.style.setProperty("--n", closed !== mark.classList.contains("shut") ? n++ : 0);
    mark.classList.toggle("shut", closed);
  });
  $("map").closest(".board").classList.toggle("won", !left);
  run(gates);
}

async function load() {
  try {
    const res = await fetch("/v1/overview?brief=1", { headers: { Accept: "application/json" } });
    if (!res.ok) throw new Error(`status ${res.status}`);
    const gates = plan((await res.json()).ways.map((w) => w.path));
    if (!gates.length) throw new Error("no ways in the answer");
    draw(gates);
    $("next").addEventListener("click", () => {
      const g = gates.find((x) => !x.closed);
      if (g) { g.closed = true; show(gates); }
      if (!gates.some((x) => !x.closed)) $("won").focus();
    });
    $("reset").addEventListener("click", () => {
      for (const g of gates) g.closed = false;
      show(gates);
      $("next").focus();
    });
  } catch (err) {
    console.error("the map did not load:", err);
    $("board-title").textContent = "The map did not load";
    $("board-note").textContent = "Load the page again, or open the live demo.";
    $("map").hidden = true;
    $("meter").hidden = true;
    $("next").hidden = true;
  }
}

function ask() {
  const form = $("ask");
  const text = () => {
    const d = new FormData(form), runs = d.getAll("runs");
    return `Hello,\n\nI would like a demo of Pencore for ${String(d.get("company")).trim()}.\n${runs.length ? `We run: ${runs.join(", ")}.\n` : ""}\n${String(d.get("name")).trim()}`;
  };
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const empty = [...form.querySelectorAll("input[required]")].filter((i) => {
      const bad = !i.value.trim();
      i.setAttribute("aria-invalid", String(bad));
      return bad;
    });
    $("problem").textContent = empty.length ? `Add your ${empty.map((i) => i.name).join(" and ")}, so we know who to reply to.` : "";
    if (empty.length) { empty[0].focus(); return; }
    $("written").hidden = false;
    location.href = `mailto:startup@ideolect.site?subject=${encodeURIComponent("Pencore demo")}&body=${encodeURIComponent(text())}`;
  });
  $("copy").addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(text());
      $("copy").textContent = "Copied";
    } catch {
      $("copy").textContent = "Could not copy; write to the address above";
    }
  });
}

load();
ask();
