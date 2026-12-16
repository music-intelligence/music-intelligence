package server

// Experiment ids renamed in v0.144, when benchmark codes moved from F1–F10 to
// C/M/U/I by area (db/migrations/0032_benchmark_codes.sql). Released briefs are
// frozen, so a brief that names the song it came from (mixes@v1, meta.mix.output)
// still says the old id; this maps it to the experiment as it is called now.
var renamedExperiments = map[string]string{
	"2026-12-f1-lyrics-to-song":      "2026-12-c1-lyrics-to-song",
	"2026-12-f1-native-instrumental": "2026-12-c1-native-instrumental",
	"2026-12-f1-text-to-song":        "2026-12-c1-text-to-song",
	"2026-12-f1-score-to-music":      "2026-12-c1-score-to-music",
	"2026-12-f4-text-to-sound":       "2026-12-c4-text-to-sound",
	"2026-12-f5-vocals":              "2026-12-m1-vocals",
	"2026-12-f8-perception":          "2026-12-u1-perception",
}

// currentExperiment is an experiment's id as it is now, for one that may have been renamed.
func currentExperiment(id string) string {
	if to, ok := renamedExperiments[id]; ok {
		return to
	}
	return id
}
