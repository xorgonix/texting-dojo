package handlers

import (
	"fmt"
	"html/template"

	"texting-dojo/llm"
)

// buildInspectorHTML renders the Vibe Inspector body: the persona's latest
// private perception plus all 12 emotional registers grouped into Connection,
// Energy, and Friction families. The same HTML powers the initial chat page
// render and the out-of-band poll refresh, so there is a single source of
// truth for the drawer markup.
func buildInspectorHTML(state llm.PersonaState, perception string) template.HTML {
	reg := func(label string, value float64) string {
		return fmt.Sprintf(`<div class="flex justify-between gap-2"><span>%s</span><span class="font-semibold tabular-nums">%.0f/10</span></div>`, label, value)
	}
	bar := func(value float64, color string) string {
		return fmt.Sprintf(`<progress class="progress %s w-full" value="%.0f" max="10"></progress>`, color, value)
	}
	group := func(title, borderClass, textClass, rows string) string {
		return fmt.Sprintf(`<div class="space-y-1 bg-base-100 p-2.5 rounded-lg border %s">
			<div class="font-bold %s text-xs uppercase tracking-wide">%s</div>
			<div class="space-y-0.5 text-xs">%s</div>
		</div>`, borderClass, textClass, title, rows)
	}

	connection := reg("Warmth", state.Warmth) + reg("Trust", state.Trust) + reg("Comfort", state.Comfort) + reg("Engagement", state.Engagement) + bar((state.Warmth+state.Trust+state.Comfort+state.Engagement)/4, "progress-success")
	energy := reg("Playfulness", state.Playfulness) + reg("Curiosity", state.Curiosity) + reg("Momentum", state.Momentum) + bar((state.Playfulness+state.Curiosity+state.Momentum)/3, "progress-info")
	friction := reg("Irritation", state.Irritation) + reg("Resistance", state.Resistance) + reg("Pressure", state.Pressure) + reg("Neediness", state.PerceivedNeediness) + bar((state.Irritation+state.Resistance+state.Pressure+state.PerceivedNeediness)/4, "progress-warning")

	perceptionBox := ""
	if perception != "" {
		perceptionBox = fmt.Sprintf(`<div class="bg-base-100 rounded-xl p-3 border border-primary/20 shadow-sm mb-3">
			<div class="text-xs font-bold uppercase tracking-wider text-primary mb-1">Persona&rsquo;s Mind</div>
			<p class="text-sm italic text-base-content/80">%s</p>
		</div>`, template.HTMLEscapeString(perception))
	}

	return template.HTML(fmt.Sprintf(`%s
	<div class="grid grid-cols-1 md:grid-cols-3 gap-3 text-base-content/80">
		%s%s%s
	</div>`,
		perceptionBox,
		group("Connection", "border-success/20", "text-success", connection),
		group("Energy", "border-info/20", "text-info", energy),
		group("Friction", "border-warning/20", "text-warning", friction),
	))
}
