package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// What follows once the news desk or an editor has saved a story, worked every minute:
//
//   - a draft that needs a person (news.review_note) is announced once, by a Discord message;
//   - a story from a judge's link credits the judge when it goes live, whoever published it;
//   - a story that goes live is scheduled in Typefully for an hour later, on every connected
//     network. Until then it can be edited or cancelled there. Correcting the story here
//     updates the post, and unpublishing or deleting it cancels the post.
//
// Nothing is ever posted twice: the row in news_social is written before Typefully is asked,
// and when its answer is lost the post is reported, not tried again.

const (
	typefullyAPI  = "https://api.typefully.com"
	socialDelay   = time.Hour
	socialSpacing = 30 * time.Minute // between two posts, so several stories don't arrive at once
	socialWindow  = 24 * time.Hour   // a story live for longer is not posted any more
	socialBackoff = 15 * time.Minute
)

// socialNetworks Typefully can post a short text to, and how long that text may be.
var socialNetworks = map[string]int{"x": 280, "bluesky": 300, "threads": 480, "mastodon": 480, "linkedin": 480}

type typefully struct {
	key, base string
	set       int64    // 0: the only one there is
	only      []string // networks to post to; empty: every connected one
	http      *http.Client
	pause     time.Time // no new posts before then, after a refusal
}

func newTypefully(key string, set int64, only []string) *typefully {
	if key == "" {
		return nil
	}
	return &typefully{key: key, base: typefullyAPI, set: set, only: only, http: &http.Client{Timeout: 30 * time.Second}}
}

// typefullyError: an answer that says no. Any other error leaves open whether it was done.
type typefullyError struct {
	status int
	msg    string
}

func (e *typefullyError) Error() string { return fmt.Sprintf("Typefully: %d %s", e.status, e.msg) }

func typefullyStatus(err error) int {
	var te *typefullyError
	if errors.As(err, &te) {
		return te.status
	}
	return 0
}

func (t *typefully) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, t.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+t.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := t.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(b, &e)
		return &typefullyError{res.StatusCode, e.Error.Message}
	}
	if err != nil || out == nil {
		return err
	}
	return json.Unmarshal(b, out)
}

type typefullyDraft struct {
	ID     int64  `json:"id"`
	Status string `json:"status"` // draft, scheduled, planned, publishing, published, error
}

func draftPath(set, id int64) string { return fmt.Sprintf("/v2/social-sets/%d/drafts/%d", set, id) }

// target: the social set to post with, and its connected networks.
func (t *typefully) target(ctx context.Context) (int64, []string, error) {
	set := t.set
	if set == 0 {
		var l struct {
			Results []struct {
				ID int64 `json:"id"`
			} `json:"results"`
		}
		if err := t.do(ctx, "GET", "/v2/social-sets?limit=50", nil, &l); err != nil {
			return 0, nil, err
		}
		if len(l.Results) != 1 {
			return 0, nil, fmt.Errorf("the Typefully account has %d social sets: name one in TYPEFULLY_SOCIAL_SET", len(l.Results))
		}
		set = l.Results[0].ID
	}
	var d struct {
		Platforms map[string]json.RawMessage `json:"platforms"`
	}
	if err := t.do(ctx, "GET", fmt.Sprintf("/v2/social-sets/%d/", set), nil, &d); err != nil {
		return 0, nil, err
	}
	var on []string
	for p, account := range d.Platforms {
		if _, known := socialNetworks[p]; known && len(account) > 0 && string(account) != "null" && (len(t.only) == 0 || slices.Contains(t.only, p)) {
			on = append(on, p)
		}
	}
	slices.Sort(on)
	if len(on) == 0 {
		return 0, nil, errors.New("no social network to post to is connected in Typefully")
	}
	return set, on, nil
}

// bareDomain: a name X turns into a link by itself ("LALAL.AI", "Audio.com").
var bareDomain = regexp.MustCompile(`(?i)\b[a-z0-9-]+(\.[a-z0-9-]+)*\.(ai|com|org|net|io|fm|xyz|co|app|dev|me|tv|ly|music)\b`)

// socialLen: how long X counts a text. Chinese, Japanese and Korean characters and emoji count
// twice, and anything that looks like an address 23.
func socialLen(s string) int {
	n := 0
	for _, d := range bareDomain.FindAllString(s, -1) {
		n += 23 - len(d)
	}
	for _, r := range s {
		if n++; r > 4351 && !(r >= 8192 && r <= 8247) {
			n++
		}
	}
	return n
}

// socialPost: the post the news desk wrote for the story, or else the story's opening.
func socialPost(written, title, text, link string, limit int) string {
	if written = strings.TrimSpace(written); written != "" && socialLen(written)+2+utf8.RuneCountInString(link) <= limit {
		return written + "\n\n" + link
	}
	return socialText(title, text, link, limit)
}

// socialText: as many whole sentences of the story as fit, in its paragraphs, and its address.
// The headline is left out: the link's preview shows it. A first sentence that is too long is
// cut at a word. The text only ever repeats the story, so a post says nothing the story doesn't.
func socialText(title, text, link string, limit int) string {
	// The address counts in full: X would count 23, but Typefully refuses a post by its real length.
	room := limit - utf8.RuneCountInString(link) - 2
	out := ""
fill:
	for _, para := range strings.Split(newsLink.ReplaceAllString(text, "$1"), "\n\n") {
		sep := "\n\n"
		for _, sentence := range sentences(para) {
			next := out + sep + sentence
			if out == "" {
				next = sentence
			}
			if socialLen(next) > room {
				break fill
			}
			out, sep = next, " "
		}
	}
	if out == "" {
		out = strings.Join(strings.Fields(newsLink.ReplaceAllString(text, "$1")), " ")
		if out == "" {
			out = title
		}
		out = cutWords(out, room)
	}
	return out + "\n\n" + link
}

// cutWords: a text cut at a word to fit, with an ellipsis; its line breaks are kept.
func cutWords(s string, room int) string {
	if socialLen(s) <= room {
		return s
	}
	for {
		i := strings.LastIndexAny(s, " \n")
		if i <= 0 {
			break
		}
		s = strings.TrimRight(s[:i], " \n,;:–-(")
		if socialLen(s+"…") <= room {
			return s + "…"
		}
	}
	for socialLen(s+"…") > room { // one long word, as in Chinese or Japanese
		r := []rune(s)
		s = string(r[:len(r)-1])
	}
	return s + "…"
}

// abbreviation: a word whose full stop doesn't end a sentence ("Inc.", "J. Cole", "Koda v. Suno").
var abbreviation = regexp.MustCompile(`^\W*(\p{Lu}|(\p{L}\.)+\p{L}|vs?|Inc|Ltd|Corp|Co|No|Nos|Dr|Mr|Mrs|Ms|St|Jr|Sr|Prof|feat|approx)\.$`)

// sentences splits plain text where a full stop is followed by a space and a capital.

func sentences(s string) []string {
	words := strings.Fields(s)
	var out []string
	start := 0
	for i, w := range words {
		end := i == len(words)-1
		if !end && strings.ContainsAny(w[len(w)-1:], ".!?") && !abbreviation.MatchString(w) {
			next, _ := utf8.DecodeRuneInString(words[i+1])
			end = strings.ToLower(string(next)) != string(next)
		}
		if end {
			out = append(out, strings.Join(words[start:i+1], " "))
			start = i + 1
		}
	}
	return out
}

// socialPlatforms: the "platforms" of a Typefully draft.
func socialPlatforms(on []string, written, title, text, link string) map[string]any {
	out := map[string]any{}
	for _, p := range on {
		out[p] = map[string]any{"enabled": true, "posts": []map[string]string{{"text": socialPost(written, title, text, link, socialNetworks[p])}}}
	}
	return out
}

// ── The worker ───────────────────────────────────────────────────────────────

func (s *Server) newsLoop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.newsTick(ctx)
		}
	}
}

func (s *Server) newsTick(ctx context.Context) {
	for _, step := range []struct {
		name string
		do   func(context.Context) error
	}{{"credit", s.creditLive}, {"alert", s.alertReviews}, {"sync posts", s.syncSocial}, {"new posts", s.queueSocial}} {
		if err := step.do(ctx); err != nil && ctx.Err() == nil {
			s.log.Warn("news: "+step.name, "err", err)
		}
	}
}

// creditLive: live stories the news desk wrote from a judge's link (an editor's are credited on saving).
func (s *Server) creditLive(ctx context.Context) error {
	var ids []int64
	if err := s.db.QueryRow(ctx, `SELECT coalesce(array_agg(DISTINCT n.id), '{}') FROM news n JOIN news_links l ON l.news_id = n.id
		WHERE `+newsPublished+` AND l.status <> 'covered' AND l.deleted_at IS NULL`).Scan(&ids); err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.creditLeads(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// alertEditor sends the site's editor a Discord message; false when none is set up here.
func (s *Server) alertEditor(text string) (bool, error) {
	if s.alertVia != nil { // tests
		return true, s.alertVia(text)
	}
	if s.discord == nil || s.cfg.DiscordAlertUser == "" {
		return false, nil
	}
	ch, err := s.discord.dg.UserChannelCreate(s.cfg.DiscordAlertUser)
	if err != nil {
		return true, err
	}
	_, err = s.discord.dg.ChannelMessageSend(ch.ID, clip(text, 1900, 40))
	return true, err
}

func (s *Server) alertReviews(ctx context.Context) error {
	rows, err := s.db.Query(ctx, `SELECT id, title, review_note FROM news WHERE status = 'draft' AND review_note <> ''
		AND review_alerted_at IS NULL AND created_at > now() - interval '7 days' ORDER BY id LIMIT 10`)
	if err != nil {
		return err
	}
	type review struct {
		id          int64
		title, note string
	}
	var all []review
	for rows.Next() {
		var r review
		if err := rows.Scan(&r.id, &r.title, &r.note); err != nil {
			rows.Close()
			return err
		}
		all = append(all, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, r := range all {
		sent, err := s.alertEditor(fmt.Sprintf("**A story needs your review:** %s\nWhy: %s\n%s/admin/news/%d", r.title, r.note, s.cfg.PublicURL, r.id))
		if err != nil {
			return err
		}
		if !sent {
			return nil
		}
		if _, err := s.db.Exec(ctx, `UPDATE news SET review_alerted_at = now() WHERE id = $1`, r.id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) socialProblem(text string) {
	s.log.Warn("news: social", "problem", text)
	if _, err := s.alertEditor("**News on social networks:** " + text); err != nil {
		s.log.Warn("news: alert", "err", err)
	}
}

// socialRefused: Typefully or its settings said no. Try again later, and say so once a day.
func (s *Server) socialRefused(err error) {
	s.typefully.pause = time.Now().Add(socialBackoff)
	if time.Since(s.socialTold) > 24*time.Hour {
		s.socialTold = time.Now()
		s.socialProblem("no post could be scheduled, and it is tried again every 15 minutes. " + err.Error())
		return
	}
	s.log.Warn("news: social", "err", err)
}

// storyLink: a story's short address, /n/<id>, which leads to its page (web/src/routes/n).
func (s *Server) storyLink(id int64) string {
	return s.cfg.PublicURL + "/n/" + strconv.FormatInt(id, 10)
}

// socialBody: what a post is made from, kept to see when a story has changed.
func socialBody(written, title, dek, link string) string {
	body := title + "\n" + dek + "\n" + link
	if written != "" {
		body += "\n" + written
	}
	return body
}

// queueSocial schedules stories that went live and have no post yet.
func (s *Server) queueSocial(ctx context.Context) error {
	t := s.typefully
	if t == nil || s.cfg.PublicURL == "" || time.Now().Before(t.pause) {
		return nil
	}
	type story struct {
		id                  int64
		title, dek, written string
		live                time.Time
	}
	rows, err := s.db.Query(ctx, `SELECT n.id, n.title, n.dek, n.social, n.live_at FROM news n
		WHERE `+newsPublished+` AND n.live_at <= now() AND n.live_at > now() - make_interval(secs => $1)
		AND NOT EXISTS (SELECT 1 FROM news_social p WHERE p.news_id = n.id) ORDER BY n.live_at, n.id`, socialWindow.Seconds())
	if err != nil {
		return err
	}
	var stories []story
	for rows.Next() {
		var n story
		if err := rows.Scan(&n.id, &n.title, &n.dek, &n.written, &n.live); err != nil {
			rows.Close()
			return err
		}
		stories = append(stories, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(stories) == 0 {
		return err
	}
	set, on, err := t.target(ctx)
	if err != nil {
		s.socialRefused(err)
		return nil
	}
	for _, n := range stories {
		// An hour after it went live, or from now when that is nearly over (the site was down).
		at := n.live.Add(socialDelay)
		if time.Until(at) < socialDelay/2 {
			at = time.Now().Add(socialDelay)
		}
		var last *time.Time
		if err := s.db.QueryRow(ctx, `SELECT max(scheduled_for) FROM news_social WHERE state IN ('scheduled', 'posted')`).Scan(&last); err != nil {
			return err
		}
		if last != nil && at.Before(last.Add(socialSpacing)) {
			at = last.Add(socialSpacing)
		}
		at = at.UTC().Truncate(time.Second)
		link := s.storyLink(n.id)
		var row int64
		err := s.db.QueryRow(ctx, `INSERT INTO news_social (news_id, state, social_set, platforms, body, scheduled_for)
			VALUES ($1, 'creating', $2, $3, $4, $5) ON CONFLICT (news_id) DO NOTHING RETURNING id`, n.id, set, on, socialBody(n.written, n.title, n.dek, link), at).Scan(&row)
		if isNotFound(err) {
			continue
		} else if err != nil {
			return err
		}
		var d typefullyDraft
		err = t.do(ctx, "POST", fmt.Sprintf("/v2/social-sets/%d/drafts", set), map[string]any{
			"draft_title": "News " + strconv.FormatInt(n.id, 10) + ": " + clipLine(n.title, 80),
			"platforms":   socialPlatforms(on, n.written, n.title, n.dek, link),
			"publish_at":  at.Format(time.RFC3339),
		}, &d)
		switch st := typefullyStatus(err); {
		case err == nil && d.ID != 0:
			if _, err := s.db.Exec(ctx, `UPDATE news_social SET state = 'scheduled', draft_id = $2, updated_at = now() WHERE id = $1`, row, d.ID); err != nil {
				return err
			}
			s.log.Info("news: post scheduled", "news", n.id, "at", at, "on", on)
		case st == http.StatusBadRequest || st == http.StatusUnprocessableEntity:
			if err := s.endSocial(ctx, row, "failed", err.Error()); err != nil {
				return err
			}
			s.socialProblem("Typefully did not accept the post for “" + n.title + "”. " + err.Error())
		case st >= 400 && st < 500: // the key, the plan or the rate limit: nothing was made
			if _, e := s.db.Exec(ctx, `DELETE FROM news_social WHERE id = $1`, row); e != nil {
				return e
			}
			s.socialRefused(err)
			return nil
		default: // a server error or a lost answer: stays "creating", reported by syncSocial
			return fmt.Errorf("news %d: %w", n.id, errors.Join(err, errors.New("no usable answer")))
		}
	}
	return nil
}

func (s *Server) endSocial(ctx context.Context, row int64, state, note string) error {
	_, err := s.db.Exec(ctx, `UPDATE news_social SET state = $2, note = $3, updated_at = now() WHERE id = $1`, row, state, note)
	return err
}

// syncSocial keeps scheduled posts in step with their stories, and notes how they ended.
func (s *Server) syncSocial(ctx context.Context) error {
	if s.typefully == nil {
		return nil
	}
	var lost []string
	if err := s.db.QueryRow(ctx, `WITH l AS (UPDATE news_social SET state = 'failed', note = 'no answer from Typefully', updated_at = now()
		WHERE state = 'creating' AND created_at < now() - interval '5 minutes' RETURNING body)
		SELECT coalesce(array_agg(split_part(body, E'\n', 1)), '{}') FROM l`).Scan(&lost); err != nil {
		return err
	}
	for _, title := range lost {
		s.socialProblem("Typefully did not answer about “" + title + "”. Look in Typefully whether the post is there; it is not tried again.")
	}

	type post struct {
		row, set, draft int64
		on              []string
		body            string
		at              time.Time
		live            bool
		news            int64
		title, dek      string
		written         string
	}
	rows, err := s.db.Query(ctx, `SELECT p.id, p.social_set, p.draft_id, p.platforms, p.body, p.scheduled_for,
		coalesce(`+newsPublished+`, false), coalesce(n.id, 0), coalesce(n.title, ''), coalesce(n.dek, ''), coalesce(n.social, '')
		FROM news_social p LEFT JOIN news n ON n.id = p.news_id WHERE p.state = 'scheduled' ORDER BY p.id`)
	if err != nil {
		return err
	}
	var posts []post
	for rows.Next() {
		var p post
		if err := rows.Scan(&p.row, &p.set, &p.draft, &p.on, &p.body, &p.at, &p.live, &p.news, &p.title, &p.dek, &p.written); err != nil {
			rows.Close()
			return err
		}
		posts = append(posts, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, p := range posts {
		body := socialBody(p.written, p.title, p.dek, s.storyLink(p.news))
		due := time.Now().After(p.at.Add(2 * time.Minute))
		if p.live && body == p.body && !due {
			continue
		}
		title, _, _ := strings.Cut(p.body, "\n")
		var d typefullyDraft
		err := s.typefully.do(ctx, "GET", draftPath(p.set, p.draft), nil, &d)
		if typefullyStatus(err) == http.StatusNotFound {
			if err := s.endSocial(ctx, p.row, "cancelled", "deleted in Typefully"); err != nil {
				return err
			}
			continue
		} else if err != nil {
			return err
		}
		switch {
		case d.Status == "published":
			err = s.endSocial(ctx, p.row, "posted", "")
			if err == nil && !p.live {
				s.socialProblem("“" + title + "” was withdrawn after it was posted. Delete the posts by hand.")
			}
		case d.Status == "error":
			err = s.endSocial(ctx, p.row, "failed", "Typefully could not publish it")
			s.socialProblem("Typefully could not publish “" + title + "”. Look at it there.")
		case d.Status == "publishing":
			continue
		case !p.live:
			err = s.typefully.do(ctx, "DELETE", draftPath(p.set, p.draft), nil, nil)
			if err == nil || typefullyStatus(err) == http.StatusNotFound {
				// The row goes too: published again, the story is posted an hour after that.
				_, err = s.db.Exec(ctx, `DELETE FROM news_social WHERE id = $1`, p.row)
			}
		case due && d.Status != "scheduled":
			err = s.endSocial(ctx, p.row, "cancelled", "taken off the schedule in Typefully")
		case body != p.body:
			err = s.typefully.do(ctx, "PATCH", draftPath(p.set, p.draft), map[string]any{"platforms": socialPlatforms(p.on, p.written, p.title, p.dek, s.storyLink(p.news))}, nil)
			if err == nil {
				_, err = s.db.Exec(ctx, `UPDATE news_social SET body = $2, updated_at = now() WHERE id = $1`, p.row, body)
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}
