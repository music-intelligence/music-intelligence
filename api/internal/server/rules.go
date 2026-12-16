package server

// The community rules every judge agrees to before their first battle: in the
// web app's battle intro or the new judge's wizard. A change of rules raises
// rulesVersion, and everyone is asked again. Keep the spec's Community rules
// (spec/src/content/docs/community.mdx) in step with this list.
//
// AI judges (service accounts) and apps voting through MCP are not asked:
// their rules are in the MCP instructions and the spec's AI judges section.

import (
	"context"
	"net/http"
)

// Version 2 added the open-data agreement (votes published as open data).
const rulesVersion = 2

type rule struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

var communityRules = []rule{
	{"Listen, then judge", "Hear both songs before you vote, and judge the music you heard."},
	{"Judge blind", "Don't try to find out which system made a song. Judge every battle on its own."},
	{"Vote your own taste", "Vote for what you prefer, never to push a system up or down: not for its maker, for money or with a group."},
	{"One person, one account", "Judge from one account only, and don't run scripts that vote for you."},
	{"Be respectful", "In comments and on your profile: no harassment, hate, spam or ads."},
}

const rulesNote = "Votes that break these rules may be removed, and accounts that keep breaking them closed."

// openData is agreed together with the rules: what of a judge's votes Music Intelligence
// publishes. Keep the spec's Open data section (governance.md) in step.
var openData = rule{"Your votes are open data",
	"So anyone can check and reuse the results, Music Intelligence publishes every counted vote: the brief, the two systems, " +
		"your choice and how long you listened, under a random number that changes with every release, never your " +
		"name or profile answers. Releases are licensed CC BY 4.0, and votes already released stay in them."}

// rulesChanges: what changed since the previous version, for judges who agreed to it.
const rulesChanges = "New since you last agreed: your votes become open data, as described below."

// GET /api/rules: the current rules.
func (s *Server) rules(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"version": rulesVersion, "rules": communityRules, "note": rulesNote,
		"data": openData, "changes": rulesChanges})
}

// agreedRulesVersion: the newest rules version this judge agreed to (0 for none).
func (s *Server) agreedRulesVersion(ctx context.Context, userID string) (int, error) {
	var v int
	err := s.db.QueryRow(ctx, `SELECT coalesce(max(version), 0) FROM rule_acceptances WHERE user_id = $1`, userID).Scan(&v)
	return v, err
}

func (s *Server) acceptedRules(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM rule_acceptances WHERE user_id = $1 AND version = $2)`, userID, rulesVersion).Scan(&ok)
	return ok, err
}

// POST /api/me/rules {version}: agree to the rules shown (a guest too).
func (s *Server) acceptRules(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Version int `json:"version"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "Invalid request.")
		return
	}
	if body.Version != rulesVersion {
		writeErr(w, http.StatusConflict, "rules_changed", "The rules have changed. Reload the page to read the new ones.")
		return
	}
	if _, err := s.db.Exec(r.Context(), `INSERT INTO rule_acceptances (user_id, version) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userFrom(r).ID, rulesVersion); err != nil {
		s.internal(w, err)
		return
	}
	s.me(w, r)
}

// needsRules: whether this request must agree to the rules first (people in the
// web app; never AI judges or MCP, and never guests: they are only trying it,
// and their trial votes don't count).
func (s *Server) needsRules(r *http.Request, u *user) (bool, error) {
	if u.Kind == "service" || u.Kind == "guest" || isMCPCall(r.Context()) {
		return false, nil
	}
	ok, err := s.acceptedRules(r.Context(), u.ID)
	return !ok, err
}

// POST /api/me/trial-votes: a registered judge who agreed to the rules counts
// the votes they made while trying battles as a guest. Without this they never
// count. The experiments they were in are rated again.
func (s *Server) countTrialVotes(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if u.Kind != "person" {
		writeErr(w, http.StatusForbidden, "not_person", "Join first: votes from trying it out count only for registered judges.")
		return
	}
	if ok, err := s.acceptedRules(r.Context(), u.ID); err != nil {
		s.internal(w, err)
		return
	} else if !ok {
		writeErr(w, http.StatusForbidden, "rules", "Agree to the community rules first.")
		return
	}
	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO jobs (kind, payload)
		SELECT 'ratings', jsonb_build_object('experiment', x.experiment_id) FROM (SELECT DISTINCT experiment_id FROM battles
			WHERE user_id = $1 AND trial AND voted_at IS NOT NULL) x
		WHERE NOT EXISTS (SELECT 1 FROM jobs j WHERE j.kind = 'ratings' AND j.status = 'queued' AND j.payload->>'experiment' = x.experiment_id)`, u.ID); err != nil {
		s.internal(w, err)
		return
	}
	if _, err := tx.Exec(ctx, `UPDATE battles SET trial = false WHERE user_id = $1 AND trial`, u.ID); err != nil {
		s.internal(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		s.internal(w, err)
		return
	}
	s.me(w, r)
}
