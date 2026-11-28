# Project memory

## Discovered durable knowledge
- Tailwind token colors must be channel triplets (`rgb(var(--x) / <alpha-value>)`); raw `var()` strings silently drop every `/alpha` utility. Verified against Context7 (Tailwind v3.1 `<alpha-value>` pattern).
- Use the shared `ins-*` classes in `frontend/src/style.css` for inspector controls (fields, ranges, chips, switches, cards) so Edit/Color/Audio/Text/Design panels stay visually identical.
- Vite build is the only runnable check here: `cd frontend && npm run build`. `npm run lint` fails on Windows (Unix `NODE_OPTIONS`) and has no ESLint config installed.
- The Design workspace now lives in `src/components/studio/` (stage-first + layer stack + motion strip). The old `src/components/design/` node-graph UI was removed; `designStore`, `designHistoryStore`, `engine/` and `designRecipes.js` remain as its data/engine layer. New UI must reuse `ins-*` classes and the `design:togglePlay` / `design:stepPlayhead` / `design:openSearch` events from `useDesignHotkeys`.
