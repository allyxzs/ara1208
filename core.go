package main

import (
	"fmt"
	"sort"
	"strings"
)

type Message struct {
	ID      string `json:"id"`
	Channel string `json:"channel"`
	Text    string `json:"text"`
}
type Input struct {
	Messages []Message `json:"messages"`
}

const demoJSON = `{"messages": [{"id": "M-1", "channel": "email", "text": "I was charged twice on my invoice this month"}, {"id": "M-2", "channel": "chat", "text": "Esqueci minha senha e n\u00e3o consigo entrar"}, {"id": "M-3", "channel": "email", "text": "Where is my delivery? The tracking stopped updating"}, {"id": "M-4", "channel": "chat", "text": "Quiero cancelar mi suscripci\u00f3n, por favor"}, {"id": "M-5", "channel": "email", "text": "The app crashes with an error when I upload a file"}, {"id": "M-6", "channel": "social", "text": "Voc\u00eas t\u00eam loja f\u00edsica em Curitiba?"}]}`

type rule struct {
	category string
	keywords []string
	draft    string
}

// Transparent keyword rules in EN/PT/ES. Drafts only: a human always reviews and sends.
var rules = []rule{
	{"billing", []string{"invoice", "charged", "billing", "cobrança", "fatura", "factura", "cobro"},
		"Thanks for writing! I found your billing question and opened a review of the charge; you will get the corrected invoice and any refund confirmation by email."},
	{"password", []string{"password", "senha", "contraseña", "login", "entrar", "acessar"},
		"Thanks for writing! Use the 'Forgot my password' link on the sign-in page to reset it safely; if the email does not arrive in 10 minutes, reply here and we will help."},
	{"shipping", []string{"delivery", "tracking", "shipping", "entrega", "rastreio", "envío", "pedido"},
		"Thanks for writing! Your order is on its way; the tracking link in your email shows the latest scan and the estimated delivery date."},
	{"cancellation", []string{"cancel", "cancelar", "cancelación", "assinatura", "suscripción"},
		"Thanks for writing! I can cancel that for you; please confirm the account email and I will process it and send the confirmation."},
	{"technical", []string{"error", "crash", "bug", "erro", "travando", "falla"},
		"Thanks for reporting this! Please try updating the app and restarting; if the error persists, reply with a screenshot and your device model so we can reproduce it."},
}

func r1(x float64) float64 { return float64(int(x*10+0.5)) / 10 }

func automate(in Input) (map[string]any, error) {
	if len(in.Messages) == 0 {
		return nil, fmt.Errorf("expected {messages: [..]} with at least one message")
	}
	items := []map[string]any{}
	drafted := 0
	byCategory := map[string]int{}
	for _, m := range in.Messages {
		if m.ID == "" || strings.TrimSpace(m.Text) == "" {
			return nil, fmt.Errorf("message missing id/text")
		}
		text := strings.ToLower(m.Text)
		best, bestHits := -1, 0
		for i, r := range rules {
			hits := 0
			for _, k := range r.keywords {
				if strings.Contains(text, k) {
					hits++
				}
			}
			if hits > bestHits {
				best, bestHits = i, hits
			}
		}
		category, draft, confidence, level := "other", "", 20.0, "warning"
		if best >= 0 {
			category = rules[best].category
			draft = rules[best].draft
			confidence = r1(60 + 15*float64(bestHits))
			if confidence > 95 {
				confidence = 95
			}
			level = "ok"
			drafted++
		} else {
			draft = "No template matched: route to a human agent."
		}
		byCategory[category]++
		items = append(items, map[string]any{
			"title": m.ID + " · " + category, "group": category,
			"detail": draft, "value": confidence, "level": level,
			"channel": m.Channel, "category": category,
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i]["value"].(float64) > items[j]["value"].(float64)
	})
	return map[string]any{
		"agente": "ara1208",
		"summary": map[string]any{
			"total": len(in.Messages), "auto_drafted": drafted,
			"coverage_pct":      r1(float64(drafted) / float64(len(in.Messages)) * 100),
			"est_minutes_saved": drafted * 4,
			"needs_human":       len(in.Messages) - drafted,
		},
		"by_category": byCategory,
		"items":       items,
	}, nil
}

func graficoSVG() string {
	var in Input
	mustJSON([]byte(demoJSON), &in)
	res, _ := automate(in)
	items := res["items"].([]map[string]any)
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 860 %d\">\n", 90+len(items)*44)
	b.WriteString("<rect width=\"100%\" height=\"100%\" fill=\"#170722\"/>\n")
	b.WriteString("<text x=\"24\" y=\"42\" fill=\"#e879f9\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"bold\">ARA 1208 · Draft confidence per message (%)</text>\n")
	for i, it := range items {
		v := it["value"].(float64)
		w := int(v / 100 * 520)
		color := "#e879f9"
		if it["level"] == "warning" {
			color = "#facc15"
		}
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" fill=\"#fbeaff\" font-family=\"sans-serif\" font-size=\"15\">%s</text><rect x=\"210\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"11\" fill=\"%s\"/><text x=\"%d\" y=\"%d\" fill=\"#c4a9d4\" font-family=\"sans-serif\" font-size=\"14\">%.0f%%</text>\n",
			86+i*44, it["title"], 68+i*44, w, color, 222+w, 86+i*44, v)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
