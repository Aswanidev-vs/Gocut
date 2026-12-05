# Project memory

## Discovered durable knowledge
- Tailwind token colors must be channel triplets (`rgb(var(--x) / <alpha-value>)`); raw `var()` strings silently drop every `/alpha` utility. Verified against Context7 (Tailwind v3.1 `<alpha-value>` pattern).
- Use the shared `ins-*` classes in `frontend/src/style.css` for inspector controls (fields, ranges, chips, switches, cards) so Edit/Color/Audio/Text/Design panels stay visually identical.
- Vite build is the only runnable check here: `cd frontend && npm run build`. `npm run lint` fails on Windows (Unix `NODE_OPTIONS`) and has no ESLint config installed.
- The Design page now lives in `src/components/fusion/` (node graph + viewer + spline editor + inspector) and Color in `src/components/color/` (scopes from the real preview frame, grade nodes, wheels, curves, LUT, grade strip). The earlier `components/design/` and `components/studio/` folders were removed; `designStore`, `designHistoryStore`, `engine/`, `designRecipes.js` and per-clip colour state are the retained data layer. New UI reuses `ins-*` classes and the `design:togglePlay` / `design:stepPlayhead` events.
- Direction for these pages is locked in project `DIRECTION.md` (surface: operate; register: instrument; engine: signal flow; dial 2; route as organizing principle). Read it before restyling Design or Color.
