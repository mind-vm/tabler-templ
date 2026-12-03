package game

// achievementsCSS is the achievements' part of the sheet. The rarity colours are the tier and signal tokens
// with their values as fallbacks (as package mark does); text is never faded: locked tiles keep their text
// in the gray the sidebar counts use (gray-700 in light mode, gray-300 in dark), and only the medal goes gray.
// The shine is a gradient whose strength a theme sets with --kit-game-shine (0 or unset: none).
const achievementsCSS = `
.kit-ach-grid{--kit-ach-sub:light-dark(var(--tblr-gray-700),var(--tblr-gray-300));display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,var(--kit-ach-min,16rem)),1fr));gap:.75rem;margin:0;padding:0;list-style:none}
.kit-ach-compact{display:flex;flex-wrap:wrap;gap:.625rem}
.kit-ach-summary{font-size:.8125rem;font-variant-numeric:tabular-nums;color:light-dark(var(--tblr-gray-700),var(--tblr-gray-300))}
.kit-ach{--kit-ach-sub:light-dark(var(--tblr-gray-700),var(--tblr-gray-300));position:relative;display:flex;align-items:flex-start;gap:.75rem;box-sizing:border-box;padding:.875rem;border:1px solid var(--tblr-border-color);border-radius:var(--tblr-border-radius);background:var(--tblr-bg-surface)}
.kit-ach-grid>li>.kit-ach{height:100%}
.kit-ach-new{padding-right:3.25rem}
.kit-ach-common{--kit-ach:var(--tblr-gray-500);--kit-ach-text:var(--kit-ach-sub)}
.kit-ach-rare{--kit-ach:var(--kit-signal-blue,#2563EB);--kit-ach-text:var(--kit-signal-blue-text,#1D4ED8)}
.kit-ach-epic{--kit-ach:var(--kit-tier-epic,#7C3AED);--kit-ach-text:var(--kit-tier-epic-text,#6D28D9)}
.kit-ach-legendary{--kit-ach:var(--kit-tier-gold,#B07A00);--kit-ach-text:var(--kit-tier-gold-text,#7A5200)}
.kit-ach-locked{--kit-ach:var(--tblr-gray-500);--kit-ach-text:var(--kit-ach-sub);border-style:dashed}
.kit-ach-icon{position:relative;display:inline-flex;flex:none;align-items:center;justify-content:center;overflow:hidden;box-sizing:border-box;width:3rem;height:3rem;border-radius:32%;font-size:1.5rem;line-height:1;color:var(--kit-ach-text);background:color-mix(in oklab,var(--kit-ach) 10%,transparent);box-shadow:inset 0 0 0 2px var(--kit-ach)}
.kit-ach-icon>*{position:relative}
.kit-ach-icon img{width:100%;height:100%;object-fit:cover}
.kit-ach-locked .kit-ach-icon{filter:grayscale(1);background:var(--tblr-bg-surface-secondary);box-shadow:inset 0 0 0 2px var(--tblr-border-color)}
.kit-ach-shine{box-shadow:var(--kit-game-glow,none)}
.kit-ach-body{flex:1 1 auto;min-width:0}
.kit-ach-title{font-weight:600;overflow-wrap:anywhere}
.kit-ach-title a{color:inherit;text-decoration:none}
.kit-ach-desc,.kit-ach-count,.kit-ach-status,.kit-ach-share{color:var(--kit-ach-sub)}
.kit-ach-desc{margin-top:.125rem;font-size:.875rem}
.kit-ach-progress{display:flex;align-items:center;gap:.5rem;margin-top:.5rem}
.kit-ach-progress .progress{flex:1 1 auto;height:.375rem}
.kit-ach-count{flex:none;font-size:.8125rem;font-variant-numeric:tabular-nums}
.kit-ach-meta{display:flex;flex-wrap:wrap;align-items:center;gap:.25rem .75rem;margin-top:.5rem;font-size:.8125rem}
.kit-ach-status{display:inline-flex;align-items:center;gap:.25rem}
.kit-ach-rarity{display:inline-block;padding:.0625rem .5rem;border-radius:var(--tblr-border-radius-pill,99px);font-size:.75rem;font-weight:600;color:var(--kit-ach-text);background:color-mix(in oklab,var(--kit-ach) 10%,transparent)}
.kit-ach .ribbon{color:var(--tblr-primary-fg,#fff)}
@supports (color:oklch(from red l c h)){.kit-ach .ribbon{color:oklch(from var(--tblr-primary) clamp(0,(0.59 - l)*1000,1) 0 0)}}
.kit-ach-mini{display:block;width:auto;height:auto;padding:0;border:0;background:none}
.kit-ach-mini .kit-ach-icon{width:3.25rem;height:3.25rem}
.kit-ach-dot{position:absolute;top:-.125rem;right:-.125rem;z-index:1;width:.75rem;height:.75rem;border-radius:50%;background:var(--tblr-primary);box-shadow:0 0 0 2px var(--tblr-bg-surface,white)}
@media (prefers-reduced-motion:no-preference){
@keyframes kit-ach-shine{0%,55%{background-position:160% 0}100%{background-position:-60% 0}}
.kit-ach-shine .kit-ach-icon::before{content:"";position:absolute;inset:0;background:linear-gradient(110deg,transparent 38%,color-mix(in srgb,var(--kit-ach) calc(var(--kit-game-shine,0)*30%),transparent) 50%,transparent 62%) 160% 0/250% 100% no-repeat;animation:kit-ach-shine 3.6s ease-in-out infinite}
}`
