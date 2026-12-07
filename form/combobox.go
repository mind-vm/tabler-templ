package form

import (
	"context"
	"encoding/json"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
)

// comboboxFallbackAttrs are the attributes of the <select> that stands in until the script runs: the id
// (the script moves it to the trigger), the name that is posted without JavaScript and the label.
func comboboxFallbackAttrs(ctx context.Context, p ComboboxProps) templ.Attributes {
	a := templ.Attributes{}
	if p.ID != "" {
		a["id"] = p.ID
	}
	if p.Name != "" {
		a["name"] = p.Name
	}
	if p.Label != "" {
		a["aria-label"] = p.Label
	}
	return describeAttrs(ctx, p.ID, a)
}

// comboboxConfig is the texts the script needs, as JSON for data-combobox-config.
func comboboxConfig(ctx context.Context) string {
	t := kit.T(ctx).Combobox
	b, _ := json.Marshal(map[string]any{
		"placeholder": t.Placeholder,
		"results": map[string]string{
			"zero": t.Results.Form(kit.PluralZero), "one": t.Results.Form(kit.PluralOne), "two": t.Results.Form(kit.PluralTwo),
			"few": t.Results.Form(kit.PluralFew), "many": t.Results.Form(kit.PluralMany), "other": t.Results.Form(kit.PluralOther)},
	})
	return string(b)
}

// comboboxCSS is the sheet of the Combobox. It builds on Tabler's combobox classes (combobox-toggle,
// combobox-menu, combobox-list, dropdown-item), so it follows the light and dark themes. Below 576 px the
// list is a sheet at the bottom of the screen.
const comboboxCSS = `.kit-combobox{position:relative;display:block}
.kit-combobox-compact{display:inline-block;max-width:100%}
.kit-combobox [hidden]{display:none!important}
.kit-combobox-trigger{display:flex;align-items:center;width:100%;text-align:start;cursor:pointer}
.kit-combobox-trigger:disabled{cursor:not-allowed;opacity:.65}
.kit-combobox-trigger.is-invalid{border-color:var(--tblr-form-invalid-border-color,#d63939)}
.kit-combobox-value{display:flex;align-items:center;gap:.5rem;min-width:0;overflow:hidden;white-space:nowrap}
.kit-combobox-value .kit-combobox-title{overflow:hidden;text-overflow:ellipsis}
.kit-combobox-value .icon{flex:none}
.kit-combobox-placeholder{color:var(--tblr-secondary-color)}
.kit-combobox-compact .kit-combobox-trigger{width:auto;max-width:100%;border-color:transparent;background-color:transparent;box-shadow:none;padding-block:.25rem}
.kit-combobox-compact .kit-combobox-trigger:hover:not(:disabled),.kit-combobox-compact .kit-combobox-trigger[aria-expanded=true],.kit-combobox-compact .kit-combobox-trigger:focus-visible{border-color:var(--tblr-border-color)}
.kit-combobox .kit-combobox-menu{top:100%;left:0;margin-top:.25rem;min-width:100%;width:max-content;max-width:min(26rem,calc(100vw - 2rem));padding:0;overflow:hidden}
.kit-combobox-compact .kit-combobox-menu{min-width:min(18rem,calc(100vw - 2rem))}
.kit-combobox.kit-combobox-up .kit-combobox-menu{top:auto;bottom:100%;margin-top:0;margin-bottom:.25rem}
.kit-combobox.kit-combobox-end .kit-combobox-menu{left:auto;right:0}
.kit-combobox .kit-combobox-menu.show{display:flex;flex-direction:column}
.kit-combobox-backdrop{display:none}
.kit-combobox-search{display:flex;flex:none;align-items:center;gap:.5rem;padding:.5rem .75rem;border-bottom:var(--tblr-border-width,1px) solid var(--tblr-border-color)}
.kit-combobox-search-icon{flex:none;color:var(--tblr-secondary-color)}
.kit-combobox-input{flex:1 1 auto;min-width:0;padding:0;border:0;outline:0;box-shadow:none;background:transparent;color:inherit;font:inherit;font-size:1rem;line-height:1.5}
.kit-combobox-input::placeholder{color:var(--tblr-secondary-color);opacity:1}
.kit-combobox-list{flex:1 1 auto;min-height:0;padding:.25rem;outline:0;max-height:min(var(--tblr-combobox-menu-max-height,300px),50vh)}
.kit-combobox-option{display:flex;align-items:center;gap:.625rem;width:100%;white-space:normal;border-radius:var(--tblr-border-radius,.25rem);cursor:pointer}
.kit-combobox-option.focus{background:var(--tblr-dropdown-link-hover-bg,rgba(var(--tblr-primary-rgb),.08));color:var(--tblr-dropdown-link-hover-color,inherit)}
.kit-combobox-option[aria-selected=true] .kit-combobox-title{font-weight:600}
.kit-combobox-option[aria-selected=true] .kit-combobox-icon{color:var(--tblr-primary)}
.kit-combobox-option[aria-disabled=true]{cursor:not-allowed;opacity:.6}
.kit-combobox-icon{flex:none;display:inline-flex;color:var(--tblr-secondary-color)}
.kit-combobox-text{display:flex;flex:1 1 auto;flex-direction:column;min-width:0}
.kit-combobox-description,.kit-combobox-reason{color:var(--tblr-secondary-color);font-size:.8125rem;line-height:1.3}
.kit-combobox-reason{font-style:italic}
.kit-combobox-badges{display:flex;flex:none;flex-wrap:wrap;justify-content:flex-end;gap:.25rem}
.kit-combobox-label:not(:first-child){margin-top:.25rem}
.kit-combobox-empty{padding:.75rem 1rem;color:var(--tblr-secondary-color)}
@media (max-width:576px){
.kit-combobox .kit-combobox-menu,.kit-combobox.kit-combobox-up .kit-combobox-menu,.kit-combobox.kit-combobox-end .kit-combobox-menu,.kit-combobox-compact .kit-combobox-menu{position:fixed!important;inset:auto 0 0 0!important;width:auto!important;min-width:0!important;max-width:none!important;margin:0!important;max-height:85vh;padding-bottom:env(safe-area-inset-bottom);border-radius:var(--tblr-border-radius-lg,.5rem) var(--tblr-border-radius-lg,.5rem) 0 0;box-shadow:0 -1rem 3rem rgba(0,0,0,.28);z-index:1080}
.kit-combobox-list{max-height:none}
.kit-combobox-option{min-height:2.75rem}
.kit-combobox-backdrop{display:block;position:fixed;inset:0;z-index:1075;background:rgba(24,36,51,.55)}
.kit-combobox .kit-combobox-backdrop[hidden]{display:none!important}
}
`

// comboboxRootAttrs are the attributes of the outer element: the component's own, then the passed ones,
// which win.
func comboboxRootAttrs(ctx context.Context, p ComboboxProps) templ.Attributes {
	a := kit.Attrs(p.Attributes)
	a = kit.Default(a, "class", kit.Classes("kit-combobox", kit.If(p.Compact, "kit-combobox-compact"), p.Class))
	a = kit.Default(a, "data-kit-combobox", true)
	a = kit.Default(a, "data-combobox-config", comboboxConfig(ctx))
	a = kit.Default(a, "data-combobox-search", !p.NoSearch)
	a = kit.Default(a, "data-combobox-disabled", p.Disabled)
	a = kit.Default(a, "data-combobox-required", p.Required)
	if p.Placeholder != "" {
		a = kit.Default(a, "data-combobox-placeholder", p.Placeholder)
	}
	return a
}

func comboboxGroupAttrs(p ComboboxGroupProps) templ.Attributes {
	a := kit.Attrs(p.Attributes)
	a = kit.Default(a, "role", "group")
	a = kit.Default(a, "class", kit.Classes("kit-combobox-group", p.Class))
	if p.Label != "" {
		a = kit.Default(a, "aria-label", p.Label)
	}
	return kit.Default(a, "data-combobox-group", true)
}

func comboboxOptionAttrs(p ComboboxOptionProps, chosen bool) templ.Attributes {
	a := kit.Attrs(p.Attributes)
	a = kit.Default(a, "role", "option")
	a = kit.Default(a, "class", kit.Classes("dropdown-item kit-combobox-option", p.Class))
	a = kit.Default(a, "aria-selected", "false")
	if p.Disabled {
		a = kit.Default(a, "aria-disabled", "true")
	}
	if p.DisabledReason != "" {
		a = kit.Default(a, "title", p.DisabledReason)
	}
	a = kit.Default(a, "data-value", p.Value)
	a = kit.Default(a, "data-combobox-option", true)
	a = kit.Default(a, "data-combobox-chosen", chosen)
	return kit.Default(a, "data-combobox-search-text", p.Title+" "+p.Description)
}
