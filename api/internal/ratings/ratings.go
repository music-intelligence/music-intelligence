package ratings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Method is stored with every board, so a ranking always says how it was made.
const Method = "bradley-terry · ties as half wins · ridge 0.05 · bootstrap 300"

// Judges is who cast the votes a board counts: people ("human") or AI judges
// ("ai", service accounts). The two are never pooled (spec: automatic scores
// are reported apart from human preference).
var Judges = []string{"human", "ai"}

// battles returns the counted votes in some experiments by one kind of judge,
// oldest first. Votes on a system no longer in the experiment do not count, nor
// trial votes (made as a guest, not opted in on joining).
func battles(ctx context.Context, db *pgxpool.Pool, experiments []string, judges string) ([]Battle, error) {
	kind := "person"
	if judges == "ai" {
		kind = "service"
	}
	rows, err := db.Query(ctx, `SELECT oa.system_id, ob.system_id, bt.choice, bt.experiment_id FROM battles bt
		JOIN outputs oa ON oa.id = bt.output_a JOIN outputs ob ON ob.id = bt.output_b
		JOIN experiments e ON e.id = bt.experiment_id JOIN users u ON u.id = bt.user_id
		WHERE bt.experiment_id = ANY($1) AND bt.voted_at IS NOT NULL AND NOT bt.trial AND u.kind = $2
			AND oa.system_id = ANY(e.systems) AND ob.system_id = ANY(e.systems)
		ORDER BY bt.voted_at, bt.id`, experiments, kind)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Battle, error) {
		var b Battle
		err := r.Scan(&b.A, &b.B, &b.Choice, &b.Stratum)
		return b, err
	})
}

// hasBoard reports whether an AI board exists already: one is kept only once
// AI judges have voted, and then stays current.
func hasBoard(ctx context.Context, db *pgxpool.Pool, column, id string) (bool, error) {
	var ok bool
	err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM leaderboards WHERE `+column+` = $1 AND judges = 'ai')`, id).Scan(&ok)
	return ok, err
}

// Experiment rates one experiment, then (with family) refreshes its family's
// board. It returns the number of people's votes rated.
func Experiment(ctx context.Context, db *pgxpool.Pool, log *slog.Logger, experiment string, family bool) (int, error) {
	var systems []string
	var code string
	err := db.QueryRow(ctx, `SELECT e.systems, t.family_code FROM experiments e JOIN tasks t ON t.id = e.task_id WHERE e.id = $1`, experiment).Scan(&systems, &code)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("unknown experiment %q", experiment)
	} else if err != nil {
		return 0, err
	}
	n := 0
	for _, judges := range Judges {
		bs, err := battles(ctx, db, []string{experiment}, judges)
		if err != nil {
			return 0, err
		}
		if judges == "ai" && len(bs) == 0 {
			if ok, err := hasBoard(ctx, db, "experiment_id", experiment); err != nil || !ok {
				if err != nil {
					return 0, err
				}
				continue
			}
		}
		rows, _ := json.Marshal(Rate(systems, bs, Options{}))
		if _, err := db.Exec(ctx, `INSERT INTO leaderboards (experiment_id, method, votes, rows, judges) VALUES ($1, $2, $3, $4, $5)`,
			experiment, Method, len(bs), rows, judges); err != nil {
			return 0, err
		}
		log.Info("rated experiment", "experiment", experiment, "judges", judges, "votes", len(bs))
		if judges == "human" {
			n = len(bs)
		}
	}
	if family {
		if _, err := Family(ctx, db, log, code); err != nil {
			return 0, err
		}
	}
	return n, nil
}

// Family is one ranking per family: Bradley-Terry over the pooled votes of all
// its experiments (every vote compares two systems on the same brief, so votes
// from different tasks can share one model). Each experiment carries equal
// weight, never raw vote volume (spec: balanced rankings).
func Family(ctx context.Context, db *pgxpool.Pool, log *slog.Logger, code string) (int, error) {
	rows, err := db.Query(ctx, `SELECT e.id, e.systems FROM experiments e JOIN tasks t ON t.id = e.task_id
		WHERE t.family_code = $1 AND e.status <> 'draft' ORDER BY e.id`, code)
	if err != nil {
		return 0, err
	}
	var ids, systems []string
	for rows.Next() {
		var id string
		var sys []string
		if err := rows.Scan(&id, &sys); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
		systems = append(systems, sys...)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	slices.Sort(systems)
	systems = slices.Compact(systems)
	if ids == nil {
		ids = []string{} // no experiment left: publish an empty board, so no stale ranking stays up
	}
	if systems == nil {
		systems = []string{}
	}
	n := 0
	for _, judges := range Judges {
		var bs []Battle
		if len(ids) > 0 {
			if bs, err = battles(ctx, db, ids, judges); err != nil {
				return 0, err
			}
		}
		if judges == "ai" && len(bs) == 0 {
			if ok, err := hasBoard(ctx, db, "family_code", code); err != nil || !ok {
				if err != nil {
					return 0, err
				}
				continue
			}
		}
		out, _ := json.Marshal(Rate(systems, bs, Options{Balance: true}))
		if _, err := db.Exec(ctx, `INSERT INTO leaderboards (family_code, experiments, method, votes, rows, judges) VALUES ($1, $2, $3, $4, $5, $6)`,
			code, ids, Method+" · pooled, tasks weighted equally", len(bs), out, judges); err != nil {
			return 0, err
		}
		log.Info("rated family", "family", code, "judges", judges, "votes", len(bs), "experiments", len(ids))
		if judges == "human" {
			n = len(bs)
		}
	}
	return n, nil
}

// All rates every experiment (drafts too, so a draft's earlier board follows
// when its counted votes change), then every family.
func All(ctx context.Context, db *pgxpool.Pool, log *slog.Logger) error {
	var exps, fams []string
	if err := db.QueryRow(ctx, `SELECT coalesce(array_agg(id ORDER BY id), '{}') FROM experiments`).Scan(&exps); err != nil {
		return err
	}
	if err := db.QueryRow(ctx, `SELECT coalesce(array_agg(DISTINCT t.family_code), '{}') FROM experiments e JOIN tasks t ON t.id = e.task_id`).Scan(&fams); err != nil {
		return err
	}
	slices.Sort(fams)
	for _, e := range exps {
		if _, err := Experiment(ctx, db, log, e, false); err != nil {
			return err
		}
	}
	for _, f := range fams {
		if _, err := Family(ctx, db, log, f); err != nil {
			return err
		}
	}
	return nil
}

// Work claims queued jobs (FOR UPDATE SKIP LOCKED, so several API processes
// can share the queue) and runs them until ctx ends. A vote queues a "ratings"
// job for its experiment; the API runs this in the background.
func Work(ctx context.Context, db *pgxpool.Pool, log *slog.Logger, poll time.Duration) {
	log.Info("jobs: waiting for work")
	for {
		var id int64
		var kind string
		var payload json.RawMessage
		err := db.QueryRow(ctx, `UPDATE jobs SET status = 'running', attempts = attempts + 1, updated_at = now()
			WHERE id = (SELECT id FROM jobs WHERE status = 'queued' AND run_after <= now()
				ORDER BY run_after FOR UPDATE SKIP LOCKED LIMIT 1)
			RETURNING id, kind, payload`).Scan(&id, &kind, &payload)
		if errors.Is(err, pgx.ErrNoRows) || err != nil {
			if err != nil && ctx.Err() == nil && !errors.Is(err, pgx.ErrNoRows) {
				log.Error("jobs: claim failed", "err", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(poll):
			}
			continue
		}
		status, msg := "done", ""
		if err := run(ctx, db, log, kind, payload); err != nil {
			// Keep going; the error is stored on the job.
			status, msg = "failed", err.Error()
			log.Error("jobs: failed", "job", id, "kind", kind, "err", err)
		}
		if _, err := db.Exec(context.WithoutCancel(ctx), `UPDATE jobs SET status = $1, error = nullif($2, ''), updated_at = now() WHERE id = $3`, status, msg, id); err != nil {
			log.Error("jobs: could not record the result", "job", id, "err", err)
		}
	}
}

func run(ctx context.Context, db *pgxpool.Pool, log *slog.Logger, kind string, payload json.RawMessage) error {
	switch kind {
	case "ratings":
		var p struct {
			Experiment string `json:"experiment"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		_, err := Experiment(ctx, db, log, p.Experiment, true)
		return err
	}
	return fmt.Errorf("unknown job kind %q", kind)
}
