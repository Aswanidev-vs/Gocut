// Clock
const clockEl = document.getElementById('clock');
function tick() {
  const d = new Date();
  if (clockEl) clockEl.textContent = d.toTimeString().slice(0, 8);
}
tick();
setInterval(tick, 1000);

// Subtle scroll-reveal for feature cards
const observer = new IntersectionObserver(
  (entries) => {
    entries.forEach((e) => {
      if (e.isIntersecting) {
        e.target.classList.add('in');
        observer.unobserve(e.target);
      }
    });
  },
  { threshold: 0.12 }
);
document.querySelectorAll('.feature-card, .design-copy, .design-mock').forEach((el) => {
  el.classList.add('reveal');
  observer.observe(el);
});
