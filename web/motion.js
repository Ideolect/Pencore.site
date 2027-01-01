// What moves as the page scrolls. The page is complete without this file; it only adds, and adds nothing for people who ask for less motion.
"use strict";
(() => {
  if (!window.gsap || !window.ScrollTrigger) return;
  gsap.registerPlugin(ScrollTrigger);
  const all = (q, from = document) => [...from.querySelectorAll(q)], one = (q) => document.querySelector(q);
  const calm = "(prefers-reduced-motion: no-preference)", mm = gsap.matchMedia();

  // On a wide screen the four pictures share one frame, and each question uncovers its own as it arrives.
  mm.add(`(min-width: 1021px) and (min-height: 600px) and ${calm}`, () => {
    const tour = one(".tour"), stops = one(".stops"), articles = all("article", tour);
    const stage = document.createElement("div"), frame = document.createElement("div"), rail = document.createElement("div"), fill = document.createElement("i");
    stage.className = "stage";
    stage.setAttribute("aria-hidden", "true");
    const pictures = articles.map((a) => a.querySelector("picture").cloneNode(true));
    for (const p of pictures) p.querySelector("img").loading = "eager"; // covered pictures must be there before they are uncovered
    frame.append(...pictures);
    stage.append(frame);
    rail.className = "rail";
    rail.append(fill);
    stops.append(rail);
    tour.append(stage);
    tour.classList.add("live");
    gsap.fromTo(frame, { rotationX: 16, scale: .9, transformPerspective: 1400, transformOrigin: "50% 100%" },
      { rotationX: 0, scale: 1, ease: "none", scrollTrigger: { trigger: tour, start: "top bottom", end: "top 10%", scrub: .5 } });
    gsap.fromTo(fill, { scaleY: 0 }, { scaleY: 1, ease: "none", scrollTrigger: { trigger: rail, start: "top center", end: "bottom center", scrub: true } });
    pictures.forEach((p, i) => {
      if (!i) return;
      gsap.timeline({ defaults: { ease: "none" }, scrollTrigger: { trigger: articles[i], start: "top 72%", end: "top 24%", scrub: .4 } })
        .fromTo(p, { clipPath: "inset(100% 0% 0% 0%)" }, { clipPath: "inset(0% 0% 0% 0%)" }, 0)
        .fromTo(p.querySelector("img"), { yPercent: 14 }, { yPercent: 0 }, 0)
        .to(pictures[i - 1].querySelector("img"), { yPercent: -10 }, 0);
    });
    return () => { stage.remove(); rail.remove(); tour.classList.remove("live"); };
  });

  mm.add(`(max-width: 1020px) and ${calm}`, () => {
    for (const s of all(".shot")) gsap.from(s, { y: 48, scale: .95, ease: "none", scrollTrigger: { trigger: s, start: "top bottom", end: "top 55%", scrub: .4 } });
  });

  mm.add(calm, () => {
    // Opacity only, never visibility: what has not risen yet must still be found by a keyboard or a screen reader.
    const risers = all("main h2, .covers dl > div, .honest, .how li > *, .book > div > p, form, details");
    gsap.set(risers, { opacity: 0, y: 28 });
    ScrollTrigger.batch(risers, { start: "top 90%", once: true,
      onEnter: (them) => gsap.to(them, { opacity: 1, y: 0, duration: .8, ease: "expo.out", stagger: .07, overwrite: true, clearProps: "transform,opacity" }) });

    const list = one(".how ol"), steps = all("li", list);
    list.classList.add("live");
    gsap.fromTo(list, { "--go": 0 }, { "--go": 1, ease: "none", scrollTrigger: { trigger: list, start: "top 75%", end: "bottom 50%", scrub: .4,
      onUpdate: (t) => steps.forEach((li, i) => li.classList.toggle("on", t.progress > i / steps.length)) } });

    gsap.from(".giant", { yPercent: 45, ease: "none", scrollTrigger: { trigger: "footer", start: "top bottom", end: "max", scrub: .4 } });
    return () => list.classList.remove("live");
  });

  // A light follows the pointer over the cards.
  for (const card of all(".covers dl > div")) card.addEventListener("pointermove", (e) => {
    const box = card.getBoundingClientRect();
    card.style.setProperty("--x", `${e.clientX - box.left}px`);
    card.style.setProperty("--y", `${e.clientY - box.top}px`);
  });
  document.fonts.ready.then(() => ScrollTrigger.refresh());
})();
