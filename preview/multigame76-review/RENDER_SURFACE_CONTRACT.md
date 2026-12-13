# HOJA multiplayer: 2D rendering contract
Review implementation, not a signed release. Source: render-surface.js.
- Keep physics, aim, touch and HUD layout in logical coordinates. Do not use canvas.width/height as game-world dimensions.
- Canvas CSS size is controlled by the protected game slot. Backing size = unrotated client size x capped device pixel ratio. ResizeObserver, window/visualViewport resize, DPR-change listener and explicit geometry callback refresh the allocation; never resize the bitmap every frame.
- Default budget: DPR <= 2, backing pixels <= 3,000,000, longest axis <= 2560. A large display may render below native density. Per-game tighter limits are supported. Temporary full-screen effects use a 2,000,000-pixel per-surface cap in this review; aggregate effect load still requires device testing.
- Call surface.begin() at draw start to establish the logical-to-backing transform; call surface.destroy() at teardown. Preserve the landscape shell's input transform; rotation must not swap the logical canvas dimensions.
- Text uses HOJA font at logical sizes; raster sprites should be adequate for the intended displayed size (Bubble sprites: 192px, pending icons: 128px). Keep original art, do not stretch low-resolution source artwork and claim new detail.
- Future Canvas2D games adopt the same module. Phaser/Three.js/WebGL games implement equivalent limits through their own renderer APIs, not by attaching a 2D context.
- Run node render-surface.test.cjs from this directory. Verify real WebView2, Chromium, Safari/iPad, portrait-to-landscape, input alignment, rapid effects, long-running frame time and memory before production integration. No device performance guarantee from sizing math alone.
