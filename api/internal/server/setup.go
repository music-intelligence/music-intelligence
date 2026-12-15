package server

// Setup check (migrations 0024, 0025; spec: listening arena, setup check).
// Optional for now: a judge checks one device's playback in up to four short
// parts, run in any order, and every vote cast from that browser while the check
// counts records which check it was made with. The web page plays the sounds and
// sends every trial; the API scores them, so the pass rules live in one place.
// Results are private to the judge.

import (
	"net/http"
	"regexp"
	"slices"
	"time"
)

// A part counts for votes this long, then the judge is asked to check again.
const setupCheckTTL = 30 * 24 * time.Hour

// Trials per part and how many must be right to pass. Chance of passing by
// guessing: stereo (all 4 of 2 sides) 6%, headphones (5 of 6 with 3 choices)
// 2%, compression at 32 kbps (all 4 of 2) 6% and at 64 kbps (5 of 6 of 2) 11%,
// bass (all 3 of 2) 13%.
const (
	stereoTrials      = 4
	headphoneTrials   = 6
	headphonePass     = 5
	compression32     = 4 // trials at 32 kbps, all to be right
	compression64     = 6 // trials at 64 kbps, run only after 32 kbps is passed
	compression64Pass = 5
	bassTrials        = 3
)

var setupDevices = []string{"wired", "wireless", "builtin", "speakers", "other"}

// The parts of a check, in the order the page offers them.
var setupParts = []string{"stereo", "headphones", "compression", "bass"}

// setupTrials: every part is optional (absent: not run on this device yet).
type setupTrials struct {
	Stereo []struct {
		Side   string `json:"side"`   // left or right: where the sound played
		Answer string `json:"answer"` // left, right or both
	} `json:"stereo,omitempty"`
	// Huggins pitch: three noises, one hides a tone heard only through headphones.
	Headphones []struct {
		Target int `json:"target"` // 1–3
		Answer int `json:"answer"`
	} `json:"headphones,omitempty"`
	// The same clip lossless and as an MP3 at kbps; the judge picks the MP3.
	// First compression32 trials at 32 kbps; if all are right, optionally
	// compression64 at 64 kbps.
	Compression []struct {
		Kbps       int    `json:"kbps"` // 32 or 64
		Clip       string `json:"clip"`
		Compressed string `json:"compressed"` // a or b
		Answer     string `json:"answer"`
	} `json:"compression,omitempty"`
	// A 50 Hz tone in one of two intervals.
	Bass []struct {
		Target string `json:"target"` // a or b
		Answer string `json:"answer"`
	} `json:"bass,omitempty"`
	// When each part was run; a part counts for setupCheckTTL from then.
	At map[string]time.Time `json:"at,omitempty"`
}

// setupResult is what the trials say, per part (nil: not run).
type setupResult struct {
	Stereo          *bool             `json:"stereo"`
	Headphones      *bool             `json:"headphones"`
	Compression     *bool             `json:"compression"` // told the 32 kbps copy apart
	CompressionKbps *int              `json:"compressionKbps"`
	Bass            *bool             `json:"bass"`
	Scores          map[string][2]int `json:"scores"` // right and out of, per part (compression32, compression64)
}

type setupCheckResp struct {
	ID         string               `json:"id"`
	CreatedAt  time.Time            `json:"createdAt"`
	ValidUntil time.Time            `json:"validUntil"`
	Device     string               `json:"device"`
	At         map[string]time.Time `json:"at"`
	setupResult
	// The "Setup checked" achievement, when this check earned it.
	Achievement *achievementDef `json:"achievement,omitempty"`
}

func oneOf(x string, xs ...string) bool { return slices.Contains(xs, x) }

// scoreSetup checks the trials' shape and scores every part run; msg is set
// when the trials are malformed.
func scoreSetup(t setupTrials) (res setupResult, msg string) {
	res.Scores = map[string][2]int{}
	pass := func(ok bool) *bool { return &ok }
	if t.Stereo == nil && t.Headphones == nil && t.Compression == nil && t.Bass == nil {
		return res, "Run at least one part."
	}

	if t.Stereo != nil {
		if len(t.Stereo) != stereoTrials {
			return res, "The left and right part is incomplete."
		}
		right := 0
		for _, x := range t.Stereo {
			if !oneOf(x.Side, "left", "right") || !oneOf(x.Answer, "left", "right", "both") {
				return res, "Invalid stereo answer."
			}
			if x.Answer == x.Side {
				right++
			}
		}
		res.Scores["stereo"] = [2]int{right, stereoTrials}
		res.Stereo = pass(right == stereoTrials)
	}

	if t.Headphones != nil {
		if len(t.Headphones) != headphoneTrials {
			return res, "The headphone part is incomplete."
		}
		right := 0
		for _, x := range t.Headphones {
			if x.Target < 1 || x.Target > 3 || x.Answer < 1 || x.Answer > 3 {
				return res, "Invalid headphone answer."
			}
			if x.Answer == x.Target {
				right++
			}
		}
		res.Scores["headphones"] = [2]int{right, headphoneTrials}
		res.Headphones = pass(right >= headphonePass)
	}

	if t.Compression != nil {
		right := map[int]int{}
		n := map[int]int{}
		for _, x := range t.Compression {
			if (x.Kbps != 32 && x.Kbps != 64) || !oneOf(x.Compressed, "a", "b") || !oneOf(x.Answer, "a", "b") {
				return res, "Invalid compression answer. If this page was open before an update, reload it."
			}
			n[x.Kbps]++
			if x.Answer == x.Compressed {
				right[x.Kbps]++
			}
		}
		if n[32] != compression32 || (n[64] != 0 && n[64] != compression64) {
			return res, "The compression part is incomplete."
		}
		heard32 := right[32] == compression32
		if n[64] > 0 && !heard32 {
			return res, "The 64 kbps level comes only after the 32 kbps one."
		}
		res.Scores["compression32"] = [2]int{right[32], compression32}
		res.Compression = pass(heard32)
		if heard32 {
			kbps := 32
			if n[64] > 0 {
				res.Scores["compression64"] = [2]int{right[64], compression64}
				if right[64] >= compression64Pass {
					kbps = 64
				}
			}
			res.CompressionKbps = &kbps
		}
	}

	if t.Bass != nil {
		if len(t.Bass) != bassTrials {
			return res, "The bass part is incomplete."
		}
		right := 0
		for _, x := range t.Bass {
			if !oneOf(x.Target, "a", "b") || !oneOf(x.Answer, "a", "b") {
				return res, "Invalid bass answer."
			}
			if x.Answer == x.Target {
				right++
			}
		}
		res.Scores["bass"] = [2]int{right, bassTrials}
		res.Bass = pass(right == bassTrials)
	}
	return res, ""
}

// partTimes gives each part run its time (now when the page sent none, or one in
// the future), and the time the check stops counting: setupCheckTTL after its
// oldest part. msg is set when a part is already too old.
func partTimes(t setupTrials, now time.Time) (at map[string]time.Time, validUntil time.Time, msg string) {
	run := map[string]bool{"stereo": t.Stereo != nil, "headphones": t.Headphones != nil, "compression": t.Compression != nil, "bass": t.Bass != nil}
	at = map[string]time.Time{}
	oldest := now
	for _, p := range setupParts {
		if !run[p] {
			continue
		}
		when, ok := t.At[p]
		if !ok || when.After(now) {
			when = now
		}
		if now.Sub(when) >= setupCheckTTL {
			return nil, time.Time{}, "A part is older than 30 days: run it again."
		}
		at[p] = when.UTC()
		if when.Before(oldest) {
			oldest = when
		}
	}
	return at, oldest.Add(setupCheckTTL).UTC(), ""
}

// POST /api/me/setup-checks: save the parts run so far on one device and score
// them. The page sends every part it has for this device each time a part
// finishes, so each row stands alone and a vote's check never changes later.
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
	res, msg := scoreSetup(body.setupTrials)
	if msg != "" {
		writeErr(w, http.StatusBadRequest, "bad_trials", msg)
		return
	}
	at, validUntil, msg := partTimes(body.setupTrials, time.Now())
	if msg != "" {
		writeErr(w, http.StatusBadRequest, "stale_part", msg)
		return
	}
	body.At = at
	ua := r.UserAgent()
	if len(ua) > 400 {
		ua = ua[:400]
	}
	resp := setupCheckResp{Device: body.Device, At: at, ValidUntil: validUntil, setupResult: res}
	err := s.db.QueryRow(ctx, `INSERT INTO setup_checks (user_id, device, stereo, headphones, compression, compression_kbps, bass, trials, user_agent, valid_until)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id::text, created_at`,
		u.ID, body.Device, res.Stereo, res.Headphones, res.Compression, res.CompressionKbps, res.Bass, body.setupTrials, ua, validUntil).
		Scan(&resp.ID, &resp.CreatedAt)
	if err != nil {
		s.internal(w, err)
		return
	}
	// The achievement wants the three main parts; bass is optional.
	if res.Stereo != nil && res.Headphones != nil && res.Compression != nil {
		if a, err := s.award(ctx, u.ID, "setup.checked"); err != nil {
			s.log.Error("award setup check", "user", u.ID, "err", err)
		} else {
			resp.Achievement = a
		}
	}
	writeJSON(w, http.StatusCreated, resp)
}

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{12}$`)

// validSetupCheck returns the id when it names one of the judge's own checks
// that still counts (its oldest part is under setupCheckTTL old), else nil: a
// vote never fails over its setup check.
func (s *Server) validSetupCheck(r *http.Request, userID, id string) *string {
	if !uuidRE.MatchString(id) {
		return nil
	}
	var out string
	err := s.db.QueryRow(r.Context(), `SELECT id::text FROM setup_checks WHERE id = $1 AND user_id = $2 AND valid_until > now()`,
		id, userID).Scan(&out)
	if err != nil {
		return nil
	}
	return &out
}
