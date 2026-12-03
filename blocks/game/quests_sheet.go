package game

// questsCSS is the quests' and the reward toast's part of the sheet. Text is never faded: secondary text is
// the gray the achievements use (gray-700 in light mode, gray-300 in dark), and a claimable quest, tinted
// with 6 % of the primary colour, takes the page's text colour for it (as the leaderboard's own row does).
// The reward is the gold tier: its text token on 10 % of its colour. Expired quests have a dashed border and
// a gray bar and icon, and say "Expired". The motion sits behind prefers-reduced-motion: no-preference.
const questsCSS = `
.kit-quests{--kit-quest-sub:light-dark(var(--tblr-gray-700),var(--tblr-gray-300));display:flex;flex-direction:column;gap:.75rem;margin:0;padding:0;list-style:none}
.kit-quest-summary{font-size:.8125rem;font-variant-numeric:tabular-nums;color:light-dark(var(--tblr-gray-700),var(--tblr-gray-300))}
.kit-quest{display:flex;align-items:flex-start;gap:.75rem;box-sizing:border-box;padding:.875rem;border:1px solid var(--tblr-border-color);border-radius:var(--tblr-border-radius);background:var(--tblr-bg-surface)}
.kit-quest-icon{display:inline-flex;flex:none;align-items:center;justify-content:center;width:2.5rem;height:2.5rem;border-radius:32%;font-size:1.25rem;line-height:1;color:var(--tblr-link-color,var(--tblr-primary));background:color-mix(in oklab,var(--tblr-primary) 10%,transparent)}
.kit-quest-body{flex:1 1 auto;min-width:0}
.kit-quest-head{display:flex;flex-wrap:wrap;align-items:baseline;justify-content:space-between;gap:.25rem .75rem}
.kit-quest-title{font-weight:600;overflow-wrap:anywhere}
.kit-quest-title a{color:inherit;text-decoration:none}
.kit-quest-title a:hover{text-decoration:underline}
.kit-quest-reward{flex:none;padding:.0625rem .5rem;border-radius:var(--tblr-border-radius-pill,99px);font-size:.8125rem;font-weight:600;font-variant-numeric:tabular-nums;color:var(--kit-tier-gold-text,#7A5200);background:color-mix(in oklab,var(--kit-tier-gold,#B07A00) 10%,transparent)}
.kit-quest-desc,.kit-quest-count,.kit-quest-status{color:var(--kit-quest-sub)}
.kit-quest-desc{margin-top:.125rem;font-size:.875rem}
.kit-quest-progress{display:flex;align-items:center;gap:.5rem;margin-top:.5rem}
.kit-quest-progress .progress{flex:1 1 auto;height:.375rem}
.kit-quest-count{flex:none;font-size:.8125rem;font-variant-numeric:tabular-nums}
.kit-quest-meta{display:flex;flex-wrap:wrap;align-items:center;gap:.25rem .75rem;margin-top:.5rem;font-size:.8125rem}
.kit-quest-meta:empty{display:none}
.kit-quest-status{display:inline-flex;align-items:center;gap:.25rem}
.kit-quest-claim{flex:none;align-self:center;margin:0}
.kit-quest-claimable{--kit-quest-sub:var(--tblr-body-color);border-color:var(--tblr-primary);background:color-mix(in oklab,var(--tblr-primary) 6%,var(--tblr-bg-surface,#fff))}
.kit-quest-done .kit-quest-icon{color:var(--kit-quest-sub);background:var(--tblr-bg-surface-secondary)}
.kit-quest-expired{border-style:dashed}
.kit-quest-expired .kit-quest-icon{filter:grayscale(1);color:var(--kit-quest-sub);background:var(--tblr-bg-surface-secondary)}
.kit-quest-expired .kit-quest-reward{color:var(--kit-quest-sub);background:var(--tblr-bg-surface-secondary)}
@media (max-width:30rem){.kit-quest{display:grid;grid-template-columns:auto minmax(0,1fr)}.kit-quest-claim{grid-column:2;justify-self:start}}
.kit-reward .toast-body{min-width:15rem}
.kit-reward-body{display:flex;align-items:center;gap:.75rem}
.kit-reward-icon{display:inline-flex;flex:none;align-items:center;justify-content:center;width:2.25rem;height:2.25rem;border-radius:50%;font-size:1.25rem;color:var(--kit-tier-gold-text,#7A5200);background:color-mix(in oklab,var(--kit-tier-gold,#B07A00) 14%,transparent)}
.kit-reward-amount{font-size:1.25rem;font-weight:700;line-height:1.2;font-variant-numeric:tabular-nums;color:var(--kit-tier-gold-text,#7A5200)}
.kit-reward-reason{font-size:.875rem}
.kit-reward-level{margin-top:.625rem}
@media (prefers-reduced-motion:no-preference){
@keyframes kit-reward-float{0%{transform:translateY(.875rem) scale(.85)}60%{transform:translateY(-.125rem) scale(1.08)}100%{transform:none}}
@keyframes kit-reward-pop{0%{transform:scale(.4)}65%{transform:scale(1.15)}100%{transform:scale(1)}}
.kit-reward-amount{animation:kit-reward-float .7s cubic-bezier(.22,1,.36,1) .1s backwards}
.kit-reward-icon{animation:kit-reward-pop .5s cubic-bezier(.34,1.56,.64,1) backwards}
}`
