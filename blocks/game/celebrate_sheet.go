package game

// The celebration card's rules. The gradient comes from the card (Tabler's card-gradient-*): it tints the
// edge and fades into the card's own background, so the text sits on the theme's surface plus at most 14 % of
// a gradient colour; the colours are checked in themes/celebrate_contrast_test.go. The text is the body
// colour, not the muted one, for the same reason. The only motion is the pop-in of the tile
// (kit-game-pop), which sits inside prefers-reduced-motion: no-preference.
const celebrateCSS = `
.kit-game-celebrate-body{display:flex;flex-direction:column;align-items:center;justify-content:center}
.kit-game-celebrate-body>*{max-width:100%}
.kit-game-celebrate .h1{margin-bottom:.5rem;overflow-wrap:anywhere}
.kit-game-celebrate-icon{display:inline-flex;font-size:3.5rem;line-height:1;color:var(--tblr-body-color)}
.kit-game-celebrate-icon .icon{width:1em;height:1em}
.kit-game-celebrate-text{max-width:36rem;margin:0 auto 1rem;color:var(--tblr-body-color)}
.kit-game-celebrate-text>p:last-child{margin-bottom:0}
.kit-game-celebrate-reward{display:inline-block;margin:0 0 .5rem;padding:.375rem 1rem;border:1px dashed var(--tblr-border-color);border-radius:var(--tblr-border-radius,4px);font-size:1.125rem;color:var(--tblr-body-color);background:var(--tblr-bg-surface,#fff)}
.kit-game-celebrate-tile{width:100%;max-width:24rem;margin-top:.5rem;text-align:start}
`
