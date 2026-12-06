package sidebar

import (
	"net/http"
	"net/url"
)

// CookieName holds the desktop state the script writes when the sidebar is toggled: "collapsed" or
// "expanded". Read it with Collapsed so the server renders the sidebar the way the user left it.
const CookieName = "kit_sidebar"

// Collapsed reports whether the user collapsed the sidebar to icons.
func Collapsed(r *http.Request) bool {
	c, err := r.Cookie(CookieName)
	return err == nil && c.Value == "collapsed"
}

// GroupsCookieName holds the state of the groups with Remember, as a query string of group id and "1" (open) or
// "0" (closed), URL-encoded: "kit-sidebar-group-today=0&projects=1".
const GroupsCookieName = "kit_sidebar_groups"

// GroupStates is the remembered state of groups by id: true is open.
type GroupStates map[string]bool

// Groups reads the groups' state the script wrote; pass it as Props.Groups so the server renders the groups the
// way the user left them. A missing or broken cookie gives nil (every group starts as its Open says).
func Groups(r *http.Request) GroupStates {
	c, err := r.Cookie(GroupsCookieName)
	if err != nil {
		return nil
	}
	raw, err := url.QueryUnescape(c.Value)
	if err != nil {
		return nil
	}
	q, err := url.ParseQuery(raw)
	if err != nil || len(q) == 0 {
		return nil
	}
	g := make(GroupStates, len(q))
	for id, v := range q {
		g[id] = v[0] == "1"
	}
	return g
}

// css is the sidebar's layout. It only uses Tabler's variables and its own (--kit-sidebar-…), so the
// app's theme decides colors:
//
//	--kit-sidebar-width            expanded width (15rem)
//	--kit-sidebar-width-collapsed  icon-only width (3.75rem)
//	--kit-sidebar-bg               background (Tabler's surface)
//	--kit-sidebar-hover            background of a hovered link
//	--kit-sidebar-active-bg        background of the current page's link
//	--kit-sidebar-active-color     text of the current page's link
//
// The neutral and primary counts (CountVariant) take a darker text than Tabler's light badges, so they keep
// 4.5:1 in every theme: gray-600 (dark mode gray-300) and the primary colour mixed with black (with white).
// A theme's own rule for .bg-primary-lt wins (Arcade: its accent).
const css = `:root{--kit-sidebar-width:15rem;--kit-sidebar-width-collapsed:3.75rem}
.kit-sidebar-inner{display:flex;flex-direction:column;height:100%;min-height:0;width:100%;padding:.75rem;background:var(--kit-sidebar-bg,var(--tblr-bg-surface));border-right:var(--tblr-border-width) solid var(--tblr-border-color)}
.kit-sidebar-header{flex:0 0 auto;display:flex;align-items:center;gap:.5rem;min-width:0;margin-bottom:1rem}
.kit-sidebar-brand{display:flex;align-items:center;gap:.625rem;min-width:0;flex:1 1 auto;padding:.25rem .375rem;color:inherit;text-decoration:none}
.kit-sidebar-brand:hover{color:inherit;text-decoration:none}
.kit-sidebar-brand-text{display:flex;flex-direction:column;min-width:0;line-height:1.25}
.kit-sidebar-brand-title{font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.kit-sidebar-brand-subtitle{font-size:.75rem;color:var(--tblr-secondary);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.kit-sidebar-top{display:flex;flex:0 0 auto;flex-direction:column;gap:.5rem;margin-bottom:.5rem}
.kit-sidebar-content{display:flex;flex-direction:column;flex:1 1 auto;min-height:0;overflow-x:hidden;overflow-y:auto}
.kit-sidebar-scroll{overscroll-behavior:contain}
.kit-sidebar-group{display:flex;flex-direction:column}
.kit-sidebar-group-end{margin-top:auto}
.kit-sidebar-label{padding:1rem .625rem .375rem;font-size:.75rem;font-weight:500;color:var(--tblr-secondary);white-space:nowrap;overflow:hidden}
.kit-sidebar-menu{display:flex;flex-direction:column;gap:2px;margin:0;padding:0;list-style:none}
.kit-sidebar-link{display:flex;align-items:center;gap:.625rem;height:2.25rem;padding:0 .625rem;border-radius:var(--tblr-border-radius);color:var(--tblr-body-color);white-space:nowrap;text-decoration:none}
.kit-sidebar-link:hover{background:var(--kit-sidebar-hover,rgba(var(--tblr-body-color-rgb),.05));color:var(--tblr-body-color);text-decoration:none}
.kit-sidebar-link.active{background:var(--kit-sidebar-active-bg,rgba(var(--tblr-body-color-rgb),.07));color:var(--kit-sidebar-active-color,var(--tblr-body-color));font-weight:500}
.kit-sidebar-link>.ti{flex:0 0 auto}
.kit-sidebar-text{flex:1 1 auto;min-width:0;overflow:hidden;text-overflow:ellipsis}
.kit-sidebar-badge{margin-left:auto}
.kit-sidebar-badge.bg-secondary-lt{color:light-dark(var(--tblr-gray-600),var(--tblr-gray-300))!important}
.kit-sidebar-badge.bg-primary-lt{color:light-dark(color-mix(in oklab,var(--tblr-primary) 65%,#000),color-mix(in oklab,var(--tblr-primary) 45%,#fff))!important}
.kit-sidebar-separator{height:var(--tblr-border-width);margin:.75rem .625rem;background:var(--tblr-border-color)}
.kit-sidebar-footer{flex:0 0 auto;margin-top:.5rem;padding-top:.625rem;border-top:var(--tblr-border-width) solid var(--tblr-border-color)}
.kit-sidebar-user{display:flex;align-items:center;gap:.625rem;width:100%;padding:.5rem .625rem;border:0;border-radius:var(--tblr-border-radius);background:none;color:inherit;text-align:left}
.kit-sidebar-user:hover,.kit-sidebar-user[aria-expanded=true]{background:var(--kit-sidebar-hover,rgba(var(--tblr-body-color-rgb),.05))}
.kit-sidebar-avatar{display:inline-flex;flex:0 0 auto;align-items:center;justify-content:center;width:2rem;height:2rem;border-radius:999px;background:rgba(var(--tblr-body-color-rgb),.08);font-size:.75rem;font-weight:600}
.kit-sidebar-user-text{display:flex;flex:1 1 auto;flex-direction:column;min-width:0;line-height:1.3}
.kit-sidebar-user-name{font-weight:500;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.kit-sidebar-user-detail{font-size:.75rem;color:var(--tblr-secondary);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.kit-sidebar-footer .dropdown-menu{min-width:15rem}
.kit-sidebar-group-toggle{display:flex;align-items:center;justify-content:space-between;width:100%;border:0;background:none;text-align:left;cursor:pointer}
.kit-sidebar-group-toggle:hover{color:var(--tblr-body-color)}
.kit-sidebar-group-chevron{transition:transform .15s ease}
.kit-sidebar-group[data-closed] .kit-sidebar-group-chevron{transform:rotate(-90deg)}
.kit-sidebar-group[data-closed]>.kit-sidebar-menu{display:none}
.kit-sidebar-item{position:relative}
.kit-sidebar-item:has(.dropdown-menu.show),.kit-sidebar-item.kit-sidebar-item-open{z-index:5}
.kit-sidebar-item>.kit-sidebar-link{padding-right:2.25rem}
.kit-sidebar-item>.kit-sidebar-actions{position:absolute;top:50%;right:.25rem;transform:translateY(-50%)}
.kit-sidebar-actions-button{display:inline-flex;align-items:center;justify-content:center;width:1.75rem;height:1.75rem;padding:0;border:0;border-radius:var(--tblr-border-radius);background:none;color:var(--tblr-secondary);opacity:0}
.kit-sidebar-item:hover .kit-sidebar-actions-button,.kit-sidebar-item:focus-within .kit-sidebar-actions-button,.kit-sidebar-actions-button[aria-expanded=true]{opacity:1}
.kit-sidebar-actions-button:hover,.kit-sidebar-actions-button[aria-expanded=true]{background:rgba(var(--tblr-body-color-rgb),.08);color:var(--tblr-body-color)}
@media (hover:none),(pointer:coarse){.kit-sidebar-actions-button{opacity:1}}
.kit-sidebar-switcher{flex:1 1 auto;min-width:0}
.kit-sidebar-switcher-button{width:100%;border:0;border-radius:var(--tblr-border-radius);background:none;text-align:left}
.kit-sidebar-switcher-button:hover,.kit-sidebar-switcher-button[aria-expanded=true]{background:var(--kit-sidebar-hover,rgba(var(--tblr-body-color-rgb),.05))}
.kit-sidebar-switcher-logo{border-radius:var(--tblr-border-radius);background:var(--tblr-primary);color:var(--tblr-primary-fg,#fff)}
.kit-sidebar-switcher .dropdown-menu{min-width:15rem}
@media (min-width:992px){
.kit-sidebar{position:fixed;top:0;bottom:0;left:0;z-index:1030;display:flex;width:var(--kit-sidebar-width);transition:width .15s ease}
.kit-sidebar~.page-wrapper{margin-left:var(--kit-sidebar-width);transition:margin-left .15s ease}
.kit-sidebar[data-collapsed]{width:var(--kit-sidebar-width-collapsed)}
.kit-sidebar[data-collapsed]~.page-wrapper{margin-left:var(--kit-sidebar-width-collapsed)}
.kit-sidebar[data-collapsed] .kit-sidebar-inner{padding:.75rem .5rem}
.kit-sidebar[data-collapsed] :is(.kit-sidebar-text,.kit-sidebar-brand-text,.kit-sidebar-user-text,.kit-sidebar-hide-collapsed){display:none}
.kit-sidebar[data-collapsed] .kit-sidebar-actions{display:none}
.kit-sidebar[data-collapsed] .kit-sidebar-item>.kit-sidebar-link{padding-right:0}
.kit-sidebar[data-collapsed] .kit-sidebar-label{height:0;padding:0;margin:.5rem 0;visibility:hidden}
.kit-sidebar[data-collapsed] :is(.kit-sidebar-link,.kit-sidebar-brand,.kit-sidebar-user){justify-content:center;padding-left:0;padding-right:0}
.kit-sidebar[data-collapsed] .kit-sidebar-link{position:relative}
.kit-sidebar[data-collapsed] .kit-sidebar-group[data-closed]>.kit-sidebar-menu{display:flex}
.kit-sidebar[data-collapsed] .kit-sidebar-switcher-button{justify-content:center;padding-left:0;padding-right:0}
.kit-sidebar[data-collapsed] .kit-sidebar-badge{position:absolute;top:.25rem;right:.25rem;min-width:0;width:.5rem;height:.5rem;padding:0;font-size:0;background:var(--tblr-red)!important}
.kit-sidebar[data-collapsed] .kit-sidebar-badge:not(.bg-red-lt){background:currentColor!important}
}
@media (max-width:991.98px){.kit-sidebar.offcanvas-lg{--tblr-offcanvas-width:17rem}.kit-sidebar-inner{border-right:0}}
@media print{.kit-sidebar{display:none!important}.kit-sidebar~.page-wrapper{margin-left:0!important}}`

// script toggles the desktop state, keeps the tooltips (title) of collapsed links and writes the cookie;
// it also folds collapsible groups (and remembers the state of those with data-kit-remember in a second
// cookie). The current item is scrolled into view by activeScript.
// The mobile sheet is Tabler's own offcanvas.
const script = `["show","hidden"].forEach(function(n){document.addEventListener(n+".bs.dropdown",function(e){var i=e.target.closest&&e.target.closest(".kit-sidebar-item");if(i)i.classList.toggle("kit-sidebar-item-open",n==="show")})});document.addEventListener("click",function(e){var b=e.target.closest&&e.target.closest("[data-kit-sidebar-toggle]");if(!b)return;var s=document.getElementById(b.getAttribute("data-kit-sidebar-toggle"));if(!s)return;var c=!s.hasAttribute("data-collapsed");s.toggleAttribute("data-collapsed",c);b.setAttribute("aria-expanded",String(!c));s.querySelectorAll("[data-kit-tooltip]").forEach(function(l){if(c)l.setAttribute("title",l.getAttribute("data-kit-tooltip"));else l.removeAttribute("title")});document.cookie="` + CookieName + `="+(c?"collapsed":"expanded")+"; path=/; max-age=31536000; samesite=lax"});document.addEventListener("click",function(e){var g=e.target.closest&&e.target.closest("[data-kit-sidebar-group]");if(!g)return;var w=g.parentElement,o=w.hasAttribute("data-closed");w.toggleAttribute("data-closed",!o);g.setAttribute("aria-expanded",String(o));var k=w.getAttribute("data-kit-remember");if(k){var m=document.cookie.match(/(?:^|; )` + GroupsCookieName + `=([^;]*)/),q=new URLSearchParams(m?decodeURIComponent(m[1]):"");q.set(k,o?"1":"0");document.cookie="` + GroupsCookieName + `="+encodeURIComponent(q.toString())+"; path=/; max-age=31536000; samesite=lax"}});`

// activeScript is the setup function of plugin.Start: it scrolls the current item (aria-current="page") of a
// scrolling list into view when the page loads and after an htmx swap, only if it is out of sight.
const activeScript = `function (root) {
	root.querySelectorAll(".kit-sidebar-content [aria-current=page]").forEach(function (a) {
		var c = a.closest(".kit-sidebar-content");
		if (!c || c.scrollHeight <= c.clientHeight) return;
		var x = a.getBoundingClientRect(), y = c.getBoundingClientRect();
		if (x.top < y.top) c.scrollTop -= y.top - x.top + 8;
		else if (x.bottom > y.bottom) c.scrollTop += x.bottom - y.bottom + 8;
	});
}`
