# Direction — Gocut Design & Color pages

**Surface:** operate (desktop app, used daily under pressure)
**Genre:** professional post-production software; register **Instrument**, borrowing Workshop's process-and-tools structure for the node graph
**Audience and context:** editors cutting short-form video on a desktop, switching between Edit, Design, Color and Audio in one window
**Job in ten seconds:** see the live frame, understand which layer or grade is active, and change one value without losing the playhead

## Material

- Exists: project clips and assets, a real FFmpeg preview frame (`playerStore.previewImage`), per-clip colour values, the node graph in `designStore`, keyframes, LUT paths
- Missing: GPU scopes for the Design viewer; a real decode of `MediaIn` frames inside the graph viewer
- Route for missing material: draw scopes from the actual preview image in canvas; render the Design viewer from the node descriptors and label a MediaIn slate honestly rather than faking a frame
- Never: invented waveform/vector data, placeholder thumbnails, fake camera or grading logos

## Dial

2 — spending the budget here: graph density, viewer size, scope legibility and the single playhead that ties them together; keeping it quiet here: chrome, buttons, labels and motion.

## Register

Instrument — because the page is a control surface for a running composition, and its proof is live values and current state. Borrow one behaviour from Workshop: tools and process arranged as a visible making sequence (the node graph).

## Engine

Everything on both pages is **signal flow**: each node takes an image, transforms it, and passes it on. That means the graph has one direction, one output, and one time source; it rules out decorative cables and any control that does not change the frame.

## Coordinates

- Organizing principle: route (source → process → output), not a gallery of effects
- Structure archetype: split with a held object — live frame held at size, graph or grade controls arranged around it
- Type mechanism: one sans family for the interface, one tabular mono for figures, units and time
- Colour ground: edit-suite graphite; accent from the selected/live state (cyan), time in amber
- Motion or verb: scrub — one playhead moves through graph, viewer and curve editor together

## Three concepts

1. Linear effect strip with cards in time order — rejected: cannot express branching, masking or parallel grades
2. **Chosen:** signal route from source to output, live frame held alongside, controls grouped by operation
3. Preset atlas with thumbnails and a preview pane — rejected: hides the composition and leaves no room for precise control

Swap test: replacing Gocut with another NLE breaks the specific node types, clip-bound grade state and the shared playhead only if the implementation is tied to this project's stores — which it is.

## Five lines

- **Product:** Gocut's Design and Color pages let an editor build layered motion graphics and grade clips locally, without leaving the desktop app.
- **Character:** exact, dense, wired.
- **World:** a post-production suite late at night — dark glass, calibrated scopes, one amber timecode.
- **Moments:** the live frame with safe-frame guides; the scopes and curve editor responding to a real frame.
- **Signature:** one amber playhead position shared by graph, viewer and spline editor; socket colours follow signal role, not decoration.

## Palette

Uses the project's channel tokens in `frontend/src/styles/tokens.css`: `--surface-well`, `--surface-app`, `--surface-panel`, `--surface-raised`, `--text-primary/secondary/muted`, `--accent` (#00D4FF), `--signal` (#F0B429), `--line`. No new hues.

## Type

- Interface: IBM Plex Sans with system fallback (`--font-ui`)
- Figures, time, units: IBM Plex Mono tabular (`--font-mono`)

## Suspended floor rules

None. Both pages are operated daily, so the full app floor applies.

## Not this

- A marketing feature grid or a simplified wizard
- Scopes that display static or invented data
- A second, independent playhead that drifts from the viewer

## Assumptions

- `designStore`, `designHistoryStore`, `engine/` and per-clip colour state are reused; only the UI is replaced
- Design node types still use descriptor preview rather than decoded video frames for MediaIn
- The Color page scopes read `playerStore.previewImage` when present and show a clear empty state otherwise
