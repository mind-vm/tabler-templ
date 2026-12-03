package game

// The leaderboard's rules. Medals take the tier tokens with the values of themes.Tiers as fallbacks; the
// viewer's own row is the primary colour at 8 % over the surface, with the text colour of the page (checked
// in themes/game_contrast_test.go). The #1 medal and the podium's first step take the --kit-game-glow hook.
// The podium's rise is the only motion and sits inside prefers-reduced-motion: no-preference.
const leaderboardCSS = `
.kit-game-board-head{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem;margin-bottom:.75rem}
.kit-game-board-title{margin:0;font-size:1rem;font-weight:600}
.kit-game-board ol{margin:0;padding:0;list-style:none}
.kit-game-row{--kit-game-gutter:.75rem;display:flex;align-items:center;gap:var(--kit-game-gutter);padding:.625rem 1rem;border-bottom:1px solid var(--tblr-border-color);border-inline-start:3px solid transparent;min-width:0}
.kit-game-rows>.kit-game-row:last-child{border-bottom:0}
.kit-game-self{--tblr-secondary-color:var(--tblr-body-color);background:color-mix(in oklab,var(--tblr-primary) 6%,var(--tblr-bg-surface,#fff));border-inline-start-color:var(--tblr-primary)}
.kit-game-rank{display:inline-flex;flex:none;align-items:center;justify-content:center;min-width:2rem;font-weight:600;font-variant-numeric:tabular-nums;color:var(--tblr-secondary-color)}
.kit-game-medal{display:inline-flex;align-items:center;justify-content:center;width:1.875rem;height:1.875rem;border-radius:50%;font-size:.875rem;font-weight:700;line-height:1;font-variant-numeric:tabular-nums;--kit-game-tier:var(--kit-tier-gold,#B07A00);--kit-game-tier-on:var(--kit-tier-gold-on,#1F1500);color:var(--kit-game-tier-on);background:var(--kit-game-tier)}
.kit-game-medal-2{--kit-game-tier:var(--kit-tier-silver,#7A828E);--kit-game-tier-on:var(--kit-tier-silver-on,#0F172A)}
.kit-game-medal-3{--kit-game-tier:var(--kit-tier-bronze,#A8612A);--kit-game-tier-on:var(--kit-tier-bronze-on,#FFFFFF)}
.kit-game-medal-1{box-shadow:var(--kit-game-glow,none)}
.kit-game-who{display:flex;flex:1 1 auto;flex-direction:column;min-width:0}
.kit-game-nameline{display:flex;align-items:center;gap:.5rem;min-width:0}
.kit-game-name{min-width:0;overflow:hidden;font-weight:500;text-overflow:ellipsis;white-space:nowrap;color:inherit}
a.kit-game-name:hover{text-decoration:underline}
.kit-game-you{flex:none;padding:.0625rem .5rem;border-radius:var(--tblr-border-radius-pill,99px);font-size:.75rem;font-weight:600;line-height:1.4;color:var(--tblr-primary-fg,#fff);background:var(--tblr-primary)}
@supports (color:oklch(from red l c h)){.kit-game-you{color:oklch(from var(--tblr-primary) clamp(0,(0.59 - l)*1000,1) 0 0)}}
.kit-game-note{overflow:hidden;font-size:.8125rem;text-overflow:ellipsis;white-space:nowrap}
.kit-game-change{flex:none;font-size:.8125rem;font-variant-numeric:tabular-nums}
.kit-game-score{flex:none;margin-inline-start:auto;font-weight:600;font-variant-numeric:tabular-nums;text-align:end}
.kit-game-step .kit-game-rank{color:inherit}
.kit-game-gap{padding:0;line-height:1.1;text-align:center;color:var(--tblr-secondary-color);border-bottom:1px solid var(--tblr-border-color)}
.kit-game-empty{margin:0;padding:1rem;text-align:center}
.kit-game-podium{display:grid;margin-bottom:.5rem!important;grid-template-columns:repeat(3,minmax(0,1fr));align-items:end;gap:.5rem;padding:1rem .75rem 0!important;border-bottom:1px solid var(--tblr-border-color)}
.kit-game-pod{flex-direction:column;justify-content:flex-end;gap:.25rem;padding:0;border:0;text-align:center}
.kit-game-pod .kit-game-who{flex:none;align-items:center;max-width:100%}
.kit-game-pod .kit-game-nameline{flex-wrap:wrap;justify-content:center;gap:.25rem}
.kit-game-pod .kit-game-name{max-width:100%}
.kit-game-pod .kit-game-note{white-space:normal}
.kit-game-pod .kit-game-score{margin:0;font-size:.875rem}
.kit-game-pod-1{order:2}
.kit-game-pod-2{order:1}
.kit-game-pod-3{order:3}
.kit-game-pod.kit-game-self{border-radius:var(--tblr-border-radius,4px) var(--tblr-border-radius,4px) 0 0;background:color-mix(in oklab,var(--tblr-primary) 6%,var(--tblr-bg-surface,#fff));border-inline-start:0;box-shadow:0 3px 0 var(--tblr-primary) inset}
.kit-game-step{display:flex;align-self:stretch;align-items:flex-start;justify-content:center;box-sizing:border-box;height:3rem;margin-top:.25rem;padding-top:.5rem;border-radius:var(--tblr-border-radius,4px) var(--tblr-border-radius,4px) 0 0;background:color-mix(in oklab,var(--kit-game-tier,var(--tblr-secondary)) 14%,var(--tblr-bg-surface,#fff));border-top:3px solid var(--kit-game-tier,var(--tblr-border-color));transform-origin:bottom}
.kit-game-pod-1{--kit-game-tier:var(--kit-tier-gold,#B07A00)}
.kit-game-pod-2{--kit-game-tier:var(--kit-tier-silver,#7A828E)}
.kit-game-pod-3{--kit-game-tier:var(--kit-tier-bronze,#A8612A)}
.kit-game-pod-1 .kit-game-step{height:5rem;box-shadow:var(--kit-game-glow,none)}
.kit-game-pod-2 .kit-game-step{height:4rem}
@media (max-width:575.98px){
.kit-game-row{padding-inline:.75rem;gap:.5rem}
.kit-game-rank{min-width:1.75rem}
.kit-game-podium{gap:.25rem;padding-inline:.25rem!important}
.kit-game-pod .avatar{--tblr-avatar-size:2.5rem}
.kit-game-pod .kit-game-note{display:none}
}
@media (prefers-reduced-motion:no-preference){
@keyframes kit-game-rise{from{transform:scaleY(0)}}
.kit-game-step{animation:kit-game-rise .7s cubic-bezier(.22,1,.36,1) backwards}
.kit-game-pod-1 .kit-game-step{animation-delay:.2s}
.kit-game-pod-3 .kit-game-step{animation-delay:.1s}
}`
