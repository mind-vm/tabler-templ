package command

// css is the palette's sheet. It takes Tabler's variables, so it follows the light and dark themes; below
// 576 px the dialog is a sheet over the whole screen. The text of the field is 1rem so iOS does not zoom.
const css = `.kit-command{width:min(40rem,calc(100% - 2rem));max-width:none;margin:12vh auto auto;padding:0;border:0;background:transparent;color:var(--tblr-body-color);overflow:visible}
.kit-command::backdrop{background:rgba(24,36,51,.55)}
.kit-command.kit-command-help{width:min(30rem,calc(100% - 2rem));margin:12vh auto auto}
.kit-command [hidden]{display:none!important}
.kit-command-panel{display:flex;flex-direction:column;max-height:min(34rem,76vh);overflow:hidden;border:var(--tblr-border-width,1px) solid var(--tblr-border-color);border-radius:var(--tblr-border-radius-lg,.5rem);background:var(--tblr-bg-surface,#fff);box-shadow:0 1rem 3rem rgba(0,0,0,.28)}
.kit-command-search{display:flex;flex:none;align-items:center;gap:.625rem;padding:.75rem 1rem;border-bottom:var(--tblr-border-width,1px) solid var(--tblr-border-color)}
.kit-command-search-icon{flex:none;color:var(--tblr-secondary-color)}
.kit-command-input{flex:1 1 auto;min-width:0;padding:0;border:0;outline:0;box-shadow:none;background:transparent;color:inherit;font:inherit;font-size:1rem;line-height:1.5}
.kit-command-input::placeholder{color:var(--tblr-secondary-color);opacity:1}
.kit-command-search:focus-within{box-shadow:inset 0 -2px 0 var(--tblr-primary)}
.kit-command-title{flex:1 1 auto;margin:0;font-size:1rem;font-weight:600}
.kit-command-busy{flex:none;visibility:hidden}
.kit-command-busy.htmx-request{visibility:visible}
.kit-command-esc,.kit-command-foot kbd{padding:.0625rem .375rem;border:var(--tblr-border-width,1px) solid var(--tblr-border-color);border-radius:var(--tblr-border-radius,.25rem);background:transparent;color:var(--tblr-secondary-color);font-family:inherit;font-size:.75rem;line-height:1.4}
.kit-command-esc{flex:none}
.kit-command-close{flex:none;display:none}
.kit-command-list{flex:1 1 auto;min-height:0;overflow-y:auto;overscroll-behavior:contain;padding:.375rem}
.kit-command-list:empty{display:none}
.kit-command-label{padding:.625rem .75rem .25rem;color:var(--tblr-secondary-color);font-size:.75rem;font-weight:600;letter-spacing:.04em;text-transform:uppercase}
.kit-command-form{display:contents}
.kit-command-item{display:flex;align-items:center;gap:.625rem;width:100%;min-height:2.5rem;padding:.5rem .75rem;border:0;border-radius:var(--tblr-border-radius,.25rem);background:transparent;color:inherit;font:inherit;text-align:start;text-decoration:none;cursor:pointer}
.kit-command-item:hover{color:inherit;text-decoration:none}
.kit-command-item[aria-selected=true]{background:rgba(var(--tblr-primary-rgb),.12);color:inherit}
.kit-command-item[aria-selected=true] .kit-command-icon{color:var(--tblr-primary)}
.kit-command-icon{flex:none;color:var(--tblr-secondary-color)}
.kit-command-text{flex:0 1 auto;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.kit-command-hint{flex:1 1 0;min-width:0;overflow:hidden;color:var(--tblr-secondary-color);font-size:.8125rem;text-overflow:ellipsis;white-space:nowrap}
.kit-command-keys{flex:none;margin-inline-start:auto}
.kit-command-text+.kit-command-keys{margin-inline-start:auto}
.kit-command-empty{flex:none;padding:1.5rem 1rem;color:var(--tblr-secondary-color);text-align:center}
.kit-command-foot{display:flex;flex:none;gap:1rem;padding:.5rem 1rem;border-top:var(--tblr-border-width,1px) solid var(--tblr-border-color);color:var(--tblr-secondary-color);font-size:.75rem}
.kit-command-foot kbd{margin-inline-end:.125rem}
.kit-command-shortcut{display:flex;align-items:center;justify-content:space-between;gap:1rem;padding:.5rem .75rem}
.kit-command-trigger{justify-content:flex-start;gap:.5rem;width:100%;color:var(--tblr-secondary-color);text-align:start}
.kit-command-trigger-text{flex:1 1 auto;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.kit-command-trigger-keys{flex:none}
@media (forced-colors:active){.kit-command-item[aria-selected=true]{outline:2px solid Highlight;outline-offset:-2px}.kit-command-panel{border-color:CanvasText}}
@media (max-width:575.98px){
.kit-command,.kit-command.kit-command-help{width:100%;height:100vh;height:100dvh;max-height:none;margin:0}
.kit-command-panel{height:100%;max-height:none;border:0;border-radius:0}
.kit-command-esc,.kit-command-foot{display:none}
.kit-command-close{display:block}
.kit-command-item{min-height:2.75rem}
}
.kit-command-close-always{display:block}`
