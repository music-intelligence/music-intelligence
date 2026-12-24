package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	anthropicopt "github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/jackc/pgx/v5/pgconn"
)

// Drafting a story from a posted link (news_links.go). A model reads the page and writes a
// short story in the house style, links what it names, picks what it covers from the
// catalogue and says what the catalogue lacks. The draft is never published by itself: it
// waits in Admin › News for an editor to check against the source. The model also says
// whether the link is news at all under the News rules; when it isn't, no draft is made
// and its reason stays with the link for the editor.
//
// Off without ANTHROPIC_API_KEY. With it, links with enough votes are drafted every few
// hours (draftLoop), and editors can draft any link from the queue.

const (
	draftModel   = "claude-opus-5-5"
	draftTimeout = 5 * time.Minute
	// draftsPerDay: at most this many automatic drafts a day, best links first.
	draftsPerDay = 6
	draftEvery   = 3 * time.Hour
)

type newsDrafter struct {
	client   anthropic.Client
	minVotes int
}

func newNewsDrafter(key string, minVotes int) *newsDrafter {
	if key == "" {
		return nil
	}
	if minVotes < 1 {
		minVotes = 3
	}
	return &newsDrafter{client: anthropic.NewClient(anthropicopt.WithAPIKey(key)), minVotes: minVotes}
}

// draftOut: what the model returns.
type draftOut struct {
	Newsworthy bool     `json:"newsworthy"`
	Reason     string   `json:"reason"`
	Title      string   `json:"title"`
	Text       string   `json:"text"`
	Section    string   `json:"section"`
	SourceName string   `json:"source_name"`
	Related    []string `json:"related"`
	Missing    []struct {
		Name string `json:"name"`
		Kind string `json:"kind"`
		URL  string `json:"url"`
	} `json:"missing"`
}

var draftSchema = json.RawMessage(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["newsworthy", "reason", "title", "text", "section", "source_name", "related", "missing"],
  "properties": {
    "newsworthy": {"type": "boolean"},
    "reason": {"type": "string"},
    "title": {"type": "string"},
    "text": {"type": "string"},
    "section": {"type": "string", "enum": ["models", "research", "apps", "industry", "rights", "culture"]},
    "source_name": {"type": "string"},
    "related": {"type": "array", "items": {"type": "string"}},
    "missing": {"type": "array", "items": {
      "type": "object", "additionalProperties": false, "required": ["name", "kind", "url"],
      "properties": {"name": {"type": "string"}, "kind": {"type": "string", "enum": ["model", "maker", "app", "hardware", "service"]}, "url": {"type": "string"}}
    }}
  }
}`)

const draftSystem = `You write short stories for "News in AI music" on Music Intelligence, an independent site that benchmarks and catalogues music and audio AI.

What counts as news: what happens outside Music Intelligence that matters to music and audio AI: new models, new research, new apps and services, and industry, rights and legal developments. Not routine software releases or minor updates, not marketing, not rumours. Music must be at the heart of it: what the story turns on (the model, paper, product, or the work in a dispute) makes, edits or understands music or sound; a case or release about text, news articles or images is not music news because music companies join or comment on it. Something must have happened (a release, a result, a launch, a deal signed, a ruling, a law passed); a step towards one (a filing, a request to join a case, a hearing date, plans) counts only when it is itself the music decision, such as a lawsuit over music being filed. If the page is not news by these rules, or you cannot read it, set newsworthy to false, say why in reason, and leave the other fields short.

A story:
- title: a plain headline of at most 110 characters that says what happened. No hype, no questions, no clickbait.
- text: two to four sentences, at most 900 characters of visible text: what happened, who did it, and why it matters. Give facts as the source reports them, and attribute claims a company makes about itself ("the company says"). Say when results are unpublished or untested. Never promote, recommend or compare favourably on anyone's behalf.
- The text is hypertext in Markdown: link what it names, in its own words. Something in the catalogue list links to its page there, by the path given (for example [Lyria 4](/models/google/lyria-4)). Anything else it names (a paper, a product page, a court filing) links to that thing's own page, using only addresses you saw in pages you fetched. Do not link the source itself in the text: it is shown under the story.
- related: the catalogue paths of what the story is about (its subjects, at most four), from the list only, most important first. Things it merely mentions in passing (a rival, a comparison) are not related.
- missing: models, makers, apps, hardware or services the story is about that the catalogue list does not have but should, each with its official page. The editors add them before publishing.
- source_name: the publication or organisation of the source page, as it calls itself.
- reason: one or two sentences on why this is (or isn't) news, and anything the editor should check.

British English, plain words, no em dashes.`

// catalogueIndex: every model, maker and service as "path: name", for the model to link to.
func (s *Server) catalogueIndex(ctx context.Context) (string, error) {
	rows, err := s.db.Query(ctx, `
		SELECT '/models/' || m.id, m.name || ' (' || v.name || ' model)' FROM models m JOIN vendors v ON v.id = m.vendor_id
		UNION ALL SELECT '/vendors/' || id, name || ' (maker)' FROM vendors
		UNION ALL SELECT CASE WHEN coalesce(meta->'kinds', '[]'::jsonb) ? 'device' THEN '/hardware/'
			WHEN coalesce(meta->'kinds', '[]'::jsonb) ?| array['local', 'hybrid', 'installed'] THEN '/apps/' ELSE '/services/' END || id,
			name || ' (app, service or device)' FROM services
		ORDER BY 1`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var b strings.Builder
	for rows.Next() {
		var path, name string
		if err := rows.Scan(&path, &name); err != nil {
			return "", err
		}
		b.WriteString(path + ": " + name + "\n")
	}
	return b.String(), rows.Err()
}

// draftLink asks the model about a link and, when it is news, saves a draft story for it.
// It returns the draft's id, or 0 when the model passed on it.
func (s *Server) draftLink(ctx context.Context, linkID int64, author any) (int64, string, error) {
	if s.drafter == nil {
		return 0, "", errors.New("drafting is off: no ANTHROPIC_API_KEY")
	}
	var link newsLinkItem
	if err := s.db.QueryRow(ctx, `SELECT url, title, site, note FROM news_links WHERE id = $1 AND deleted_at IS NULL AND status IN ('open', 'drafted')`, linkID).
		Scan(&link.URL, &link.Title, &link.Site, &link.Note); err != nil {
		return 0, "", err
	}
	catalogue, err := s.catalogueIndex(ctx)
	if err != nil {
		return 0, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, draftTimeout)
	defer cancel()
	prompt := fmt.Sprintf("Today is %s.\n\nA judge posted this link for News:\nURL: %s\nTitle: %s\nTheir note: %s\n\nFetch the page (and, if you need to, pages it links to) and write the story.\n\n<catalogue>\n%s</catalogue>",
		time.Now().Format("2 January 2006"), link.URL, link.Title, orNone(link.Note), catalogue)
	msg, err := s.drafter.client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
		Model:     draftModel,
		MaxTokens: 16000,
		System:    []anthropic.BetaTextBlockParam{{Text: draftSystem}},
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(prompt))},
		Tools: []anthropic.BetaToolUnionParam{
			{OfWebFetchTool20260318: &anthropic.BetaWebFetchTool20260318Param{MaxUses: anthropic.Int(4)}},
		},
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffortHigh,
			Format: anthropic.BetaJSONOutputFormatParam{Schema: draftSchema},
		},
		// A refusal is served again by another model instead of ending the draft.
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	})
	if err != nil {
		return 0, "", err
	}
	if msg.StopReason == anthropic.BetaStopReasonRefusal {
		return 0, "", errors.New("the model declined to draft this link")
	}
	var text string
	for _, b := range msg.Content {
		if t, ok := b.AsAny().(anthropic.BetaTextBlock); ok {
			text = t.Text
		}
	}
	var out draftOut
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		return 0, "", fmt.Errorf("draft unreadable (stop: %s): %w", msg.StopReason, err)
	}
	note := strings.TrimSpace(out.Reason)
	if len(out.Missing) > 0 {
		var m []string
		for _, x := range out.Missing {
			m = append(m, fmt.Sprintf("%s (%s, %s)", x.Name, x.Kind, x.URL))
		}
		note += " Not in the catalogue yet: " + strings.Join(m, "; ") + "."
	}
	note = clipText(note, 1000)
	if !out.Newsworthy {
		_, err := s.db.Exec(ctx, `UPDATE news_links SET ai_note = $2 WHERE id = $1`, linkID, "Not news, says the model: "+note)
		return 0, note, err
	}
	// Only catalogue pages that exist, in the form the editor uses.
	var related []string
	for _, p := range out.Related {
		p = strings.TrimRight(strings.TrimSpace(p), "/")
		if newsRelated.MatchString(p) && !slices.Contains(related, p) && len(related) < 8 {
			related = append(related, p)
		}
	}
	if missing, err := s.missingRelated(ctx, related); err == nil {
		related = slices.DeleteFunc(related, func(p string) bool { return slices.Contains(missing, p) })
	}
	if related == nil {
		related = []string{}
	}
	in := newsInput{Kind: "brief", Title: out.Title, Dek: out.Text, Section: out.Section, SourceName: clipLine(out.SourceName, 80),
		SourceURL: link.URL, Related: related, Status: "draft"}
	if msg := in.check(); msg != "" {
		// Too long or malformed: keep it for the editor anyway, trimmed to fit.
		in.Title = clipLine(in.Title, 160)
		note = clipText("The draft needs work: "+msg+" "+note, 1000)
	}
	// A draft made by the loop is announced to the editor (news_social.go); one an editor asked for is not.
	reviewNote := ""
	if author == nil {
		reviewNote = clipText("Written from a judge's link. "+note, 1000)
	}
	var newsID int64
	for i := 0; i < 5; i++ {
		slug := in.Slug
		if i > 0 {
			slug = fmt.Sprintf("%s-%d", in.Slug, i+1)
		}
		err = s.db.QueryRow(ctx, `INSERT INTO news (kind, slug, title, dek, section, source_name, source_url, related, status, author_id, review_note)
			VALUES ('brief', $1, $2, $3, $4, $5, $6, $7, 'draft', $8, $9) RETURNING id`,
			slug, in.Title, in.Dek, in.Section, in.SourceName, in.SourceURL, in.Related, author, reviewNote).Scan(&newsID)
		var pg *pgconn.PgError
		if !(errors.As(err, &pg) && pg.Code == "23505") {
			break
		}
	}
	if err != nil {
		return 0, note, err
	}
	_, err = s.db.Exec(ctx, `UPDATE news_links SET status = 'drafted', news_id = $2, ai_note = $3 WHERE id = $1`, linkID, newsID, note)
	return newsID, note, err
}

func orNone(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(none)"
	}
	return s
}

// clipText: at most n characters, line breaks kept.
func clipText(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return strings.TrimSpace(string(r[:n-1])) + "…"
}

// adminDraftNewsLink: POST /api/admin/news/links/{id}/draft. Takes a minute or two.
func (s *Server) adminDraftNewsLink(w http.ResponseWriter, r *http.Request) {
	if s.drafter == nil {
		writeErr(w, http.StatusServiceUnavailable, "drafting_off", "Drafting is off: the API has no ANTHROPIC_API_KEY.")
		return
	}
	id, _ := newsLinkID(r)
	newsID, note, err := s.draftLink(r.Context(), id, userFrom(r).ID)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such link, or it is already covered or passed.")
		return
	} else if err != nil {
		s.log.Warn("news draft", "link", id, "err", err)
		writeErr(w, http.StatusBadGateway, "draft_failed", "The draft didn't work: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"newsId": newsID, "note": note})
}

// draftLoop drafts the best links that enough judges voted for, a few a day.
func (s *Server) draftLoop(ctx context.Context) {
	t := time.NewTicker(draftEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		var today int
		if err := s.db.QueryRow(ctx, `SELECT count(*) FROM news WHERE author_id IS NULL AND created_at > now() - interval '1 day'`).Scan(&today); err != nil {
			s.log.Warn("news drafts", "err", err)
			continue
		}
		if today >= draftsPerDay {
			continue
		}
		rows, err := s.db.Query(ctx, `SELECT l.id FROM news_links l WHERE l.deleted_at IS NULL AND l.status = 'open' AND l.ai_note = ''
			AND l.created_at > now() - interval '7 days'
			AND (SELECT count(*) FROM news_link_votes v WHERE v.link_id = l.id) >= $1
			ORDER BY `+newsLinkScore+` DESC LIMIT $2`, s.drafter.minVotes, min(2, draftsPerDay-today))
		if err != nil {
			s.log.Warn("news drafts", "err", err)
			continue
		}
		var ids []int64
		for rows.Next() {
			var id int64
			if rows.Scan(&id) == nil {
				ids = append(ids, id)
			}
		}
		rows.Close()
		for _, id := range ids {
			if newsID, _, err := s.draftLink(ctx, id, nil); err != nil {
				s.log.Warn("news draft", "link", id, "err", err)
				// Not tried again by the loop; an editor can still draft it.
				_, _ = s.db.Exec(ctx, `UPDATE news_links SET ai_note = $2 WHERE id = $1 AND ai_note = ''`, id, clipText("The automatic draft failed: "+err.Error(), 1000))
			} else {
				s.log.Info("news draft", "link", id, "news", newsID)
			}
		}
	}
}
