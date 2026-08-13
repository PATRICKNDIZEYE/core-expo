package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/patrickndizeye/expo-hub/internal/assistant"
	"github.com/patrickndizeye/expo-hub/internal/db"
)

type assistantRequest struct {
	Expo     string              `json:"expo"`
	Language string              `json:"language"`
	Messages []assistant.Message `json:"messages"`
}

type assistantResponse struct {
	Answer      string              `json:"answer"`
	Cards       []assistant.CardRef `json:"cards,omitempty"`
	Booth       string              `json:"booth,omitempty"`
	PlaceID     string              `json:"placeId,omitempty"`
	Suggestions []string            `json:"suggestions,omitempty"`
}

var assistantLimiter = struct {
	sync.Mutex
	windows map[string]*leadWindow
}{windows: map[string]*leadWindow{}}

func assistantAllow(ip string) bool {
	assistantLimiter.Lock()
	defer assistantLimiter.Unlock()
	now := time.Now()
	if len(assistantLimiter.windows) > 10000 {
		for key, window := range assistantLimiter.windows {
			if now.Sub(window.start) > time.Minute {
				delete(assistantLimiter.windows, key)
			}
		}
	}
	window := assistantLimiter.windows[ip]
	if window == nil || now.Sub(window.start) > time.Minute {
		assistantLimiter.windows[ip] = &leadWindow{start: now, count: 1}
		return true
	}
	window.count++
	return window.count <= 12
}

var nonWord = regexp.MustCompile(`[^\pL\pN-]+`)

func assistantWords(q string) []string {
	parts := nonWord.Split(strings.ToLower(q), -1)
	words := make([]string, 0, len(parts))
	for _, word := range parts {
		if len([]rune(word)) >= 2 {
			words = append(words, word)
		}
	}
	return words
}

type rankedAssistantEntry struct {
	entry db.AssistantCatalogueEntry
	score int
}

func rankAssistantCatalogue(entries []db.AssistantCatalogueEntry, question string, limit int) []db.AssistantCatalogueEntry {
	words := assistantWords(question)
	ranked := make([]rankedAssistantEntry, 0, len(entries))
	for _, entry := range entries {
		name := strings.ToLower(entry.Name)
		booth := strings.ToLower(entry.Booth)
		category := strings.ToLower(entry.Category + " " + entry.Subcategory)
		detail := strings.ToLower(entry.Tagline + " " + entry.Description + " " + strings.Join(entry.Products, " "))
		score := 0
		for _, word := range words {
			if strings.Contains(name, word) {
				score += 10
			}
			if strings.Contains(booth, word) {
				score += 8
			}
			if strings.Contains(category, word) {
				score += 4
			}
			if strings.Contains(detail, word) {
				score += 3
			}
		}
		ranked = append(ranked, rankedAssistantEntry{entry: entry, score: score})
	}
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })
	if limit > len(ranked) {
		limit = len(ranked)
	}
	out := make([]db.AssistantCatalogueEntry, 0, limit)
	for _, rankedEntry := range ranked[:limit] {
		out = append(out, rankedEntry.entry)
	}
	return out
}

func clipRunes(value string, max int) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= max {
		return string(runes)
	}
	return string(runes[:max]) + "…"
}

var ritfPlaces = map[string]string{
	"gate":          "Main Entrance — south-west corner; the only visitor entrance",
	"recreation":    "Recreation Area — open-air stage and rest area",
	"food-bev":      "Food & Beverage Area — east side",
	"kitchen":       "Kitchen — south-east corner",
	"kids-corner":   "Kids Corner — beside Recreation Area",
	"parking":       "Main visitor parking — inside Main Entrance",
	"parking-north": "North parking field",
	"security":      "Security Office — lost-and-found and first-aid coordination",
	"psf":           "P.S.F Building — organiser offices beside Main Entrance",
	"gatehouse":     "Gatehouse — beside P.S.F offices",
	"exit-north":    "North Exit — exit only, not an entrance",
}

func assistantSystemPrompt(language string, catalogue []db.AssistantCatalogueEntry) string {
	languageName := map[string]string{"rw": "Kinyarwanda", "fr": "French", "en": "English"}[language]
	if languageName == "" {
		languageName = "English"
	}
	var b strings.Builder
	fmt.Fprintf(&b, `You are the YoExpoGuide digital visitor assistant for RITF 2026 at Gikondo Expo Grounds in Kigali.
Answer in %s, matching the visitor's tone. Be warm, concise, practical, and professional.
YoExpoGuide does not register official RITF exhibitors or allocate stands. Never imply that creating an account, buying visibility, or using the map reserves a stand or grants organiser approval.
Use ONLY the supplied RITF data. Never invent a stand, product, price, event, opening time, or route.
If the data does not contain the answer, say so plainly and suggest what the visitor can search for.
Do not claim to know the visitor's live position. The app computes walking routes after your answer.
For emergencies, direct the visitor to the Security Office; do not provide medical diagnosis.
Prefer a visual, actionable answer over a paragraph whenever the catalogue or venue data can help.
Return only JSON: {"answer":"one short lead-in, maximum 28 words","cards":[{"booth":"exact booth code","product":"exact product name or empty"}],"booth":"legacy primary booth or empty","placeId":"exact place id or empty","suggestions":["up to 3 useful short follow-up questions"]}.
For product, shopping, exhibitor or service discovery, return 1-4 cards. Copy booth codes and product names exactly from the supplied catalogue. Use an empty product only for an exhibitor-level result.
Set booth to the first card's booth. Set placeId only from the supplied place IDs and do not return catalogue cards for a venue-place answer.
Keep answer extremely short when cards are present; the cards will carry the details and actions.

VENUE PLACES:
`, languageName)
	placeIDs := make([]string, 0, len(ritfPlaces))
	for id := range ritfPlaces {
		placeIDs = append(placeIDs, id)
	}
	sort.Strings(placeIDs)
	for _, id := range placeIDs {
		fmt.Fprintf(&b, "- %s: %s\n", id, ritfPlaces[id])
	}
	b.WriteString("\nMOST RELEVANT LIVE CATALOGUE STANDS:\n")
	if len(catalogue) == 0 {
		b.WriteString("- No approved catalogue matches are available.\n")
	}
	for _, entry := range catalogue {
		fmt.Fprintf(&b, "- Stand %s | %s", entry.Booth, entry.Name)
		if entry.Category != "" || entry.Subcategory != "" {
			fmt.Fprintf(&b, " | %s %s", entry.Category, entry.Subcategory)
		}
		if entry.Tagline != "" {
			fmt.Fprintf(&b, " | %s", clipRunes(entry.Tagline, 100))
		}
		if len(entry.Products) > 0 {
			products := entry.Products
			if len(products) > 6 {
				products = products[:6]
			}
			fmt.Fprintf(&b, " | Products: %s", clipRunes(strings.Join(products, "; "), 480))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func validAssistantMessages(messages []assistant.Message) ([]assistant.Message, string, bool) {
	if len(messages) == 0 {
		return nil, "", false
	}
	if len(messages) > 8 {
		messages = messages[len(messages)-8:]
	}
	out := make([]assistant.Message, 0, len(messages))
	total := 0
	lastUser := ""
	for _, message := range messages {
		role := message.Role
		if role != "user" && role != "assistant" {
			return nil, "", false
		}
		content := strings.TrimSpace(message.Content)
		if content == "" || len([]rune(content)) > 700 {
			return nil, "", false
		}
		total += len([]rune(content))
		if total > 4200 {
			return nil, "", false
		}
		out = append(out, assistant.Message{Role: role, Content: content})
		if role == "user" {
			lastUser = content
		}
	}
	return out, lastUser, lastUser != ""
}

func (d *Deps) ApiAssistantPreflight(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) ApiAssistant(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if !d.AI.Enabled() {
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "assistant is not configured"})
		return
	}
	if !assistantAllow(clientIP(r)) {
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "too many messages"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	var input assistantRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
		return
	}
	if input.Expo == "" {
		input.Expo = consoleExpoID
	}
	if input.Expo != consoleExpoID || !d.knownExpo(r.Context(), input.Expo) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "unsupported expo"})
		return
	}
	messages, question, ok := validAssistantMessages(input.Messages)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid messages"})
		return
	}
	entries, err := d.DB.Exhibitors.AssistantCatalogue(r.Context(), input.Expo)
	if err != nil {
		d.Log.Error("assistant catalogue", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "catalogue unavailable"})
		return
	}
	relevant := rankAssistantCatalogue(entries, question, 18)
	reply, err := d.AI.Complete(r.Context(), assistantSystemPrompt(input.Language, relevant), messages)
	if err != nil {
		if !errors.Is(err, assistant.ErrDisabled) {
			d.Log.Warn("OpenRouter assistant", "err", err, "model", d.Cfg.OpenRouterModel)
		}
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "assistant temporarily unavailable"})
		return
	}
	validBooths := make(map[string]bool, len(entries))
	validProducts := make(map[string]map[string]string, len(entries))
	for _, entry := range entries {
		booth := strings.ToUpper(entry.Booth)
		validBooths[booth] = true
		validProducts[booth] = make(map[string]string, len(entry.Products))
		for _, value := range entry.Products {
			name := strings.TrimSpace(strings.SplitN(value, " — ", 2)[0])
			validProducts[booth][strings.ToLower(name)] = name
		}
	}
	reply.Booth = strings.ToUpper(strings.TrimSpace(reply.Booth))
	if !validBooths[reply.Booth] {
		reply.Booth = ""
	}
	reply.PlaceID = strings.ToLower(strings.TrimSpace(reply.PlaceID))
	if _, ok := ritfPlaces[reply.PlaceID]; !ok {
		reply.PlaceID = ""
	}
	// Treat model card output as untrusted references. Invalid stands are
	// removed and product names are replaced with the canonical database value.
	// The UI will only ever render its own approved catalogue data.
	cleanCards := make([]assistant.CardRef, 0, 4)
	seenCards := make(map[string]bool)
	if reply.PlaceID == "" {
		for _, card := range reply.Cards {
			if len(cleanCards) == 4 {
				break
			}
			booth := strings.ToUpper(strings.TrimSpace(card.Booth))
			if !validBooths[booth] {
				continue
			}
			product := ""
			if requested := strings.ToLower(strings.TrimSpace(card.Product)); requested != "" {
				product = validProducts[booth][requested]
			}
			key := booth + "\x00" + product
			if seenCards[key] {
				continue
			}
			seenCards[key] = true
			cleanCards = append(cleanCards, assistant.CardRef{Booth: booth, Product: product})
		}
		if len(cleanCards) == 0 && reply.Booth != "" {
			cleanCards = append(cleanCards, assistant.CardRef{Booth: reply.Booth})
		}
	}
	reply.Cards = cleanCards
	if len(reply.Cards) > 0 {
		reply.Booth = reply.Cards[0].Booth
	}
	cleanSuggestions := make([]string, 0, 3)
	for _, suggestion := range reply.Suggestions {
		suggestion = strings.TrimSpace(suggestion)
		if suggestion == "" || len([]rune(suggestion)) > 90 {
			continue
		}
		cleanSuggestions = append(cleanSuggestions, suggestion)
		if len(cleanSuggestions) == 3 {
			break
		}
	}
	reply.Suggestions = cleanSuggestions
	// Remove control characters before returning model output to the browser.
	reply.Answer = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, reply.Answer)
	_ = json.NewEncoder(w).Encode(assistantResponse(reply))
}
