package game

// The streak's rules. A day is a disc with its own glyph: done is filled with the primary colour and the
// text colour the level badge uses (4.5:1 on any primary), frozen is a primary tint with the body colour,
// missed is the body colour, today has a ring and a halo, a future day a dashed ring. The flame is the gold tier's text
// colour. Checked in themes/streak_contrast_test.go. The only motion, the flame's flicker while the streak
// is at risk, sits inside prefers-reduced-motion: no-preference.
const streakCSS = `
.kit-game-streak-head{display:flex;align-items:center;gap:.75rem;margin-bottom:1rem}
.kit-game-flame{display:inline-flex;flex:none;align-items:center;justify-content:center;font-size:1.75rem;line-height:1;color:var(--kit-tier-gold-text,#7A5200);transform-origin:50% 90%}
.kit-game-streak-count{display:flex;flex-direction:column;min-width:0}
.kit-game-streak-days{font-size:1.25rem;font-weight:600;line-height:1.2;font-variant-numeric:tabular-nums}
.kit-game-streak-best{font-size:.8125rem;font-variant-numeric:tabular-nums}
.kit-game-week{display:grid;grid-template-columns:repeat(7,minmax(0,1fr));gap:.25rem;margin:0;padding:0;list-style:none}
.kit-game-day{display:flex;flex-direction:column;align-items:center;gap:.375rem;min-width:0}
.kit-game-day-name{max-width:100%;overflow:hidden;font-size:.75rem;font-weight:500;text-overflow:ellipsis;white-space:nowrap;color:var(--tblr-body-color)}
.kit-game-day[aria-current] .kit-game-day-name{font-weight:700}
.kit-game-day-mark{box-sizing:border-box;display:inline-flex;align-items:center;justify-content:center;width:2.25rem;height:2.25rem;border:2px solid var(--tblr-border-color);border-radius:50%;font-size:1.125rem;line-height:1;color:var(--tblr-body-color);background:var(--tblr-bg-surface,#fff)}
.kit-game-day-done .kit-game-day-mark{border-color:var(--tblr-primary);color:var(--tblr-primary-fg,#fff);background:var(--tblr-primary)}
@supports (color:oklch(from red l c h)){.kit-game-day-done .kit-game-day-mark{color:oklch(from var(--tblr-primary) clamp(0,(0.59 - l)*1000,1) 0 0)}}
.kit-game-day-frozen .kit-game-day-mark{border-color:var(--tblr-primary);color:var(--tblr-body-color);background:color-mix(in oklab,var(--tblr-primary) 10%,var(--tblr-bg-surface,#fff))}
.kit-game-day-today .kit-game-day-mark{border-color:var(--tblr-primary);color:var(--tblr-body-color)}
.kit-game-day-future .kit-game-day-mark{border-style:dashed}
.kit-game-day[aria-current] .kit-game-day-mark{box-shadow:0 0 0 3px color-mix(in oklab,var(--tblr-primary) 25%,transparent)}
.kit-game-risk{display:flex;align-items:center;gap:.5rem;margin:1rem 0 0;padding:.5rem .75rem;border-radius:var(--tblr-border-radius,4px);font-size:.875rem;color:var(--tblr-body-color);background:color-mix(in oklab,var(--kit-tier-gold,#B07A00) 14%,var(--tblr-bg-surface,#fff));border-inline-start:3px solid var(--kit-tier-gold,#B07A00)}
@media (max-width:575.98px){
.kit-game-day-mark{width:2rem;height:2rem;font-size:1rem}
.kit-game-day-name{font-size:.6875rem}
}
@media (prefers-reduced-motion:no-preference){
@keyframes kit-game-flicker{0%,100%{transform:scale(1) rotate(0)}30%{transform:scale(1.12,.94) rotate(-4deg)}60%{transform:scale(.94,1.1) rotate(3deg)}}
.kit-game-risky .kit-game-flame{animation:kit-game-flicker 1.4s ease-in-out infinite}
}`
