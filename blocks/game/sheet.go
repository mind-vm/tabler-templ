package game

import "github.com/mind-vm/tabler-templ/internal/csp"

// styles is the package's sheet, rendered once per page by Styles.
var styles = csp.Sheet("blocks/game", css+leaderboardCSS+achievementsCSS+streakCSS+questsCSS+celebrateCSS)

// The sheet takes colours from the theme's tokens only. The blocks that follow use the tier tokens (--kit-tier-*) with the values of
// themes.Tiers as fallbacks, as package mark does for its markings. The two hooks --kit-game-glow and
// --kit-game-shine default to nothing. Every keyframe and animation sits inside
// prefers-reduced-motion: no-preference, so the default is still.
const css = `.kit-game-badge{--kit-game-badge:2.5rem;box-sizing:border-box;display:inline-flex;flex:none;align-items:center;justify-content:center;min-width:var(--kit-game-badge);height:var(--kit-game-badge);padding:0 .3em;font-size:calc(var(--kit-game-badge)*.44);font-weight:700;line-height:1;font-variant-numeric:tabular-nums;color:var(--tblr-primary-fg,#fff);background:var(--tblr-primary);border-radius:32%;box-shadow:var(--kit-game-glow,none)}
@supports (color:oklch(from red l c h)){.kit-game-badge{color:oklch(from var(--tblr-primary) clamp(0,(0.59 - l)*1000,1) 0 0)}}
.kit-game-badge-sm{--kit-game-badge:1.75rem}
.kit-game-badge-lg{--kit-game-badge:4rem}
.kit-game-level{display:flex;align-items:center;gap:.75rem;min-width:0}
.kit-game-level-lg{gap:1rem}
.kit-game-level-body{flex:1 1 auto;min-width:0}
.kit-game-level-head{display:flex;flex-wrap:wrap;align-items:baseline;justify-content:space-between;column-gap:.75rem;margin-bottom:.375rem}
.kit-game-level-title{font-weight:600;overflow-wrap:anywhere}
.kit-game-level-lg .kit-game-level-title{font-size:1.25rem}
.kit-game-level-xp,.kit-game-level-foot{font-size:.8125rem;font-variant-numeric:tabular-nums}
.kit-game-level-foot{margin-top:.375rem}
.kit-game-level .progress{height:.5rem}
.kit-game-level-sm .progress{height:.375rem}
.kit-game-level-lg .progress{height:.75rem}
.kit-game-ring{position:relative;display:inline-flex;flex:none;padding:6px;vertical-align:middle}
.kit-game-ring-bar{position:absolute;inset:0;border-radius:50%;-webkit-mask:radial-gradient(farthest-side,#0000 calc(100% - 4px),#000 calc(100% - 3px));mask:radial-gradient(farthest-side,#0000 calc(100% - 4px),#000 calc(100% - 3px));background:conic-gradient(var(--tblr-link-color,var(--tblr-primary)) calc(var(--kit-game-pct,0)*1%),var(--tblr-border-color) 0)}
.kit-game-ring>.avatar{border-radius:50%}
.kit-game-ring-badge{position:absolute;right:-.25rem;bottom:-.25rem;line-height:0}
.kit-game-ring-badge .kit-game-badge{--kit-game-badge:1.375rem;box-shadow:0 0 0 2px var(--tblr-bg-surface,#fff),var(--kit-game-glow,0 0 #0000)}
@media (prefers-reduced-motion:no-preference){
@keyframes kit-game-grow{from{width:var(--kit-game-from)}}
@keyframes kit-game-pop{0%{transform:scale(.5);opacity:0}60%{transform:scale(1.18);opacity:1}100%{transform:scale(1)}}
.kit-game-grow .progress-bar{animation:kit-game-grow 1s cubic-bezier(.22,1,.36,1) .15s backwards}
.kit-game-pop{animation:kit-game-pop .6s cubic-bezier(.34,1.56,.64,1) backwards}
}`
