package server

// Setup check (migration 0024; spec: listening arena, setup check). Optional for
// now: a judge checks one device's playback in four short steps, and every vote
// cast from that browser within setupCheckTTL records which check it was made
// with. The web page plays the sounds and sends every trial; the API scores
// them, so the pass rules live in one place. Results are private to the judge.

import (
	"net/http"
	"regexp"
	"slices"
	"time"
)

// A check counts for votes this long, then the judge is asked to check again.
const setupCheckTTL = 30 * 24 * time.Hour

// Trials per step and how many must be right to pass. Chance of passing by
// guessing: stereo (all 4 of 2 sides) 6%, headphones (5 of 6 with 3 choices)
// 2%, compression (5 of 6 with 2) 11%, bass (all 3 of 2) 13%.
const (
	stereoTrials      = 4
	headphoneTrials   = 6
	headphonePass     = 5
	compressionTrials = 6
	compressionPass   = 5
	bassTrials        = 3
)

var setupDevices = []string{"wired", "wireless", "builtin", "speakers", "other"}

type setupTrials struct {
	Stereo []struct {
		Side   string `json:"side"`   // left or right: where the sound played
		Answer string `json:"answer"` // left, right or both
	} `json:"stereo"`
	// Huggins pitch: three noises, one hides a tone heard only through headphones.
	Headphones []struct {
		Target int `json:"target"` // 1–3
		Answer int `json:"answer"`
	} `json:"headphones"`
	// The same clip lossless and at 64 kbps; the judge picks the compressed one.
	Compression []struct {
		Clip       string `json:"clip"`
		Compressed string `json:"compressed"` // a or b
		Answer     string `json:"answer"`
	} `json:"compression"`
	// Optional: a 50 Hz tone in one of two intervals.
	Bass []struct {
		Target string `json:"target"` // a or b
		Answer string `json:"answer"`
	} `json:"bass"`
}

type setupCheckResp struct {
	ID          string    `json:"id"`
	CreatedAt   time.Time `json:"createdAt"`
	Device      string    `json:"device"`
	Stereo      bool      `json:"stereo"`
	Headphones  bool      `json:"headphones"`
	Compression bool      `json:"compression"`
	Bass        *bool     `json:"bass"`
	// How many were right, per step, to show the judge.
	Scores map[string][2]int `json:"scores"`
	// The "Setup checked" achievement, when this check earned it.
	Achievement *achievementDef `json:"achievement,omitempty"`
}

// scoreSetup checks the trials' shape and scores every step; ok is false with a
// message when the trials are malformed.
func scoreSetup(t setupTrials) (stereo, headphones, compression bool, bass *bool, scores map[string][2]int, msg string) {
	scores = map[string][2]int{}
	if len(t.Stereo) != stereoTrials || len(t.Headphones) != headphoneTrials || len(t.Compression) != compressionTrials ||
		(t.Bass != nil && len(t.Bass) != bassTrials) {
		return false, false, false, nil, nil, "The check is incomplete."
	}
	right := 0
	for _, x := range t.Stereo {
		if (x.Side != "left" && x.Side != "right") || !slices.Contains([]string{"left", "right", "both"}, x.Answer) {
			return false, false, false, nil, nil, "Invalid stereo answer."
		}
		if x.Answer == x.Side {
			right++
		}
	}
	scores["stereo"] = [2]int{right, stereoTrials}
	stereo = right == stereoTrials

	right = 0
	for _, x := range t.Headphones {
		if x.Target < 1 || x.Target > 3 || x.Answer < 1 || x.Answer > 3 {
			return false, false, false, nil, nil, "Invalid headphone answer."
		}
		if x.Answer == x.Target {
			right++
		}
	}
	scores["headphones"] = [2]int{right, headphoneTrials}
	headphones = right >= headphonePass

	right = 0
	for _, x := range t.Compression {
		if (x.Compressed != "a" && x.Compressed != "b") || (x.Answer != "a" && x.Answer != "b") {
			return false, false, false, nil, nil, "Invalid compression answer."
		}
		if x.Answer == x.Compressed {
			right++
		}
	}
	scores["compression"] = [2]int{right, compressionTrials}
	compression = right >= compressionPass

	if t.Bass != nil {
		right = 0
		for _, x := range t.Bass {
			if (x.Target != "a" && x.Target != "b") || (x.Answer != "a" && x.Answer != "b") {
				return false, false, false, nil, nil, "Invalid bass answer."
			}
			if x.Answer == x.Target {
				right++
			}
		}
		scores["bass"] = [2]int{right, bassTrials}
		ok := right == bassTrials
		bass = &ok
	}
	return stereo, headphones, compression, bass, scores, ""
}

// POST /api/me/setup-checks: save a finished check and score it.
func (s *Server) saveSetupCheck(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userFrom(r)
	if u.Kind == "service" {
		writeErr(w, http.StatusForbidden, "forbidden", "AI judges don't listen through a device.")
		return
	}
	var body struct {
		Device string `json:"device"`
		setupTrials
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "Invalid setup check.")
		return
	}
	if !slices.Contains(setupDevices, body.Device) {
		writeErr(w, http.StatusBadRequest, "bad_device", "Say what you are listening on.")
		return
	}
	stereo, headphones, compression, bass, scores, msg := scoreSetup(body.setupTrials)
	if msg != "" {
		writeErr(w, http.StatusBadRequest, "bad_trials", msg)
		return
	}
	ua := r.UserAgent()
	if len(ua) > 400 {
		ua = ua[:400]
	}
	resp := setupCheckResp{Device: body.Device, Stereo: stereo, Headphones: headphones, Compression: compression, Bass: bass, Scores: scores}
	err := s.db.QueryRow(ctx, `INSERT INTO setup_checks (user_id, device, stereo, headphones, compression, bass, trials, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id::text, created_at`,
		u.ID, body.Device, stereo, headphones, compression, bass, body.setupTrials, ua).Scan(&resp.ID, &resp.CreatedAt)
	if err != nil {
		s.internal(w, err)
		return
	}
	if a, err := s.award(ctx, u.ID, "setup.checked"); err != nil {
		s.log.Error("award setup check", "user", u.ID, "err", err)
	} else {
		resp.Achievement = a
	}
	writeJSON(w, http.StatusCreated, resp)
}

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{12}$`)

// validSetupCheck returns the id when it names one of the judge's own checks
// made within setupCheckTTL, else nil: a vote never fails over its setup check.
func (s *Server) validSetupCheck(r *http.Request, userID, id string) *string {
	if !uuidRE.MatchString(id) {
		return nil
	}
	var out string
	err := s.db.QueryRow(r.Context(), `SELECT id::text FROM setup_checks WHERE id = $1 AND user_id = $2 AND created_at > $3`,
		id, userID, time.Now().Add(-setupCheckTTL)).Scan(&out)
	if err != nil {
		return nil
	}
	return &out
}
